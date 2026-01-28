package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/joho/godotenv"
	"github.com/sorn221/tg-custom-clothing-bot/internal/ai"
	"github.com/sorn221/tg-custom-clothing-bot/internal/bot"
	"github.com/sorn221/tg-custom-clothing-bot/internal/config"
	"github.com/sorn221/tg-custom-clothing-bot/internal/storage"
	"github.com/sorn221/tg-custom-clothing-bot/pkg/logger"
	"go.uber.org/zap"
)

func main() {
	// Загружаем .env файл
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Инициализация логгера
	debug := os.Getenv("DEBUG") == "true"
	if err := logger.Init(debug); err != nil {
		log.Fatal("Failed to initialize logger:", err)
	}
	defer logger.Logger.Sync()

	zap.L().Info("Starting Clothing Customization Bot")

	// Загрузка конфигурации
	cfg, err := config.Load()
	if err != nil {
		zap.L().Fatal("Failed to load config", zap.Error(err))
	}

	// Инициализация Telegram бота
	zap.L().Info("Initializing Telegram bot")
	tgBot, err := tgbotapi.NewBotAPI(cfg.TelegramToken)
	if err != nil {
		zap.L().Fatal("Failed to create bot", zap.Error(err))
	}

	tgBot.Debug = debug
	zap.L().Info("Authorized", zap.String("account", tgBot.Self.UserName))

	// Инициализация AI генератора
	zap.L().Info("Initializing AI generator", zap.String("provider", cfg.AIProvider))
	var generator ai.Generator

	switch cfg.AIProvider {
	case "stable_diffusion":
		generator = ai.NewStableDiffusionAPI(cfg.AIAPIURL, "./uploads/generated")
	case "dalle":
		// generator = ai.NewDalle(cfg.AIAPIKey)
		zap.L().Fatal("DALL-E not implemented yet")
	default:
		zap.L().Fatal("Unsupported AI provider", zap.String("provider", cfg.AIProvider))
	}

	// Инициализация хранилища
	zap.L().Info("Connecting to database")
	repo, err := storage.NewPostgresRepository(cfg.DatabaseURL)
	if err != nil {
		zap.L().Fatal("Failed to connect to database", zap.Error(err))
	}
	defer repo.Close()

	// Инициализация rate limiter
	zap.L().Info("Initializing rate limiter")
	rateLimiter, err := bot.NewRateLimiter(cfg.RedisURL, cfg.RateLimit, time.Minute)
	if err != nil {
		zap.L().Fatal("Failed to create rate limiter", zap.Error(err))
	}

	// Создание обработчика
	handler := bot.NewHandler(tgBot, generator, repo, rateLimiter, cfg.MaxWorkers)

	// Настройка обновлений
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := tgBot.GetUpdatesChan(u)

	// Graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)

	// Запуск обработчика
	go func() {
		zap.L().Info("Bot started, waiting for messages...")
		for update := range updates {
			// Оборачиваем в rate limit middleware
			handlerFunc := handler.WithRateLimit(handler.HandleCommand)
			handlerFunc(update)
		}
	}()

	// Ожидание сигнала завершения
	sig := <-sigChan
	zap.L().Info("Received signal, shutting down", zap.String("signal", sig.String()))

	// Дополнительное время для graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(ctx, 30*time.Second)
	defer shutdownCancel()

	// Здесь можно добавить очистку ресурсов

	zap.L().Info("Bot shutdown completed")
}
