package bot

import (
	"fmt"
	"strings"
	"sync"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/sorn221/tg-custom-clothing-bot/internal/ai"
	"github.com/sorn221/tg-custom-clothing-bot/internal/storage"
	"go.uber.org/zap"
)

type BotHandler struct {
	bot         *tgbotapi.BotAPI
	generator   ai.Generator
	repo        storage.Repository
	rateLimiter *RateLimiter
	userStates  map[int64]UserState
	mu          sync.RWMutex
	jobQueue    chan GenerationJob
	workers     int
}

// Обновим конструктор
func NewHandler(bot *tgbotapi.BotAPI, gen ai.Generator, repo storage.Repository,
	rateLimiter *RateLimiter, workers int) *BotHandler {

	handler := &BotHandler{
		bot:         bot,
		generator:   gen,
		repo:        repo,
		rateLimiter: rateLimiter,
		userStates:  make(map[int64]UserState),
		jobQueue:    make(chan GenerationJob, 100),
		workers:     workers,
	}

	for i := 0; i < workers; i++ {
		go handler.worker(i)
	}

	return handler
}

// Добавим обработку истории
func (h *BotHandler) HandleCommand(update tgbotapi.Update) {
	if update.Message == nil {
		return
	}

	switch update.Message.Text {
	case "/start":
		h.sendWelcome(update.Message.Chat.ID)
	case "/generate":
		h.startGeneration(update.Message.Chat.ID, update.Message.From.ID)
	case "/history":
		h.showHistory(update.Message.Chat.ID, update.Message.From.ID)
	case "/styles":
		h.showStyles(update.Message.Chat.ID)
	case "/help":
		h.showHelp(update.Message.Chat.ID)
	default:
		h.HandleUpdate(update)
	}
}

func (h *BotHandler) showHistory(chatID, userID int64) {
	requests, err := h.repo.GetUserRequests(userID, 10, 0)
	if err != nil {
		zap.L().Error("Failed to get history", zap.Error(err))
		msg := tgbotapi.NewMessage(chatID, "❌ Ошибка при получении истории")
		h.bot.Send(msg)
		return
	}

	if len(requests) == 0 {
		msg := tgbotapi.NewMessage(chatID, "📭 У вас пока нет созданных дизайнов")
		h.bot.Send(msg)
		return
	}

	var builder strings.Builder
	builder.WriteString("📜 *История ваших запросов:*\n\n")

	for i, req := range requests {
		builder.WriteString(fmt.Sprintf("%d. *%s*\n", i+1, req.GarmentType))
		builder.WriteString(fmt.Sprintf("   Стиль: %s\n", req.Style))
		builder.WriteString(fmt.Sprintf("   Статус: %s\n", req.Status))
		builder.WriteString(fmt.Sprintf("   Дата: %s\n\n", req.CreatedAt.Format("02.01.2006 15:04")))
	}

	msg := tgbotapi.NewMessage(chatID, builder.String())
	msg.ParseMode = "Markdown"
	h.bot.Send(msg)
}

func (h *BotHandler) showStyles(chatID int64) {
	styles := h.generator.GetAvailableStyles()
	garments := h.generator.GetAvailableGarments()

	var builder strings.Builder
	builder.WriteString("🎨 *Доступные стили:*\n")
	for _, style := range styles {
		builder.WriteString(fmt.Sprintf("• %s\n", style))
	}

	builder.WriteString("\n👕 *Типы одежды:*\n")
	for _, garment := range garments {
		builder.WriteString(fmt.Sprintf("• %s\n", garment))
	}

	msg := tgbotapi.NewMessage(chatID, builder.String())
	msg.ParseMode = "Markdown"
	h.bot.Send(msg)
}

func (h *BotHandler) showHelp(chatID int64) {
	helpText := `🆘 *Помощь по использованию бота*

*Основные команды:*
/generate - Начать создание нового дизайна
/history - Показать историю ваших запросов
/styles - Показать доступные стили и типы одежды
/help - Показать это сообщение

*Процесс генерации:*
1. Используйте /generate
2. Опишите вашу идею в деталях
3. Выберите стиль из предложенных
4. Выберите тип одежды
5. Подождите 15-30 секунд

*Советы по промптам:*
• Будьте конкретны в описании
• Добавляйте детали: цвета, текстуры, элементы
• Пример хорошего промпта: "фиолетовый дракон с золотыми узорами и огненными крыльями на черном фоне"

*Ограничения:*
• Максимальная длина описания: 1000 символов
• Запрещённый контент: насилие, нюд, незаконная деятельность
• Лимит: 10 запросов в минуту`

	msg := tgbotapi.NewMessage(chatID, helpText)
	msg.ParseMode = "Markdown"
	h.bot.Send(msg)
}
