package bot

import (
	"context"
	"fmt"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type RateLimiter struct {
	client *redis.Client
	limit  int
	window time.Duration
}

func NewRateLimiter(redisURL string, limit int, window time.Duration) (*RateLimiter, error) {
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}

	client := redis.NewClient(opt)

	// Проверяем подключение
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return &RateLimiter{
		client: client,
		limit:  limit,
		window: window,
	}, nil
}

func (rl *RateLimiter) Allow(userID int64) (bool, error) {
	ctx := context.Background()
	key := fmt.Sprintf("rate_limit:%d", userID)

	// Используем Redis Lua script для атомарной проверки
	script := `
        local key = KEYS[1]
        local limit = tonumber(ARGV[1])
        local window = tonumber(ARGV[2])
        local current = redis.call('INCR', key)
        
        if current == 1 then
            redis.call('EXPIRE', key, window)
        end
        
        return current <= limit
    `

	result, err := rl.client.Eval(ctx, script, []string{key}, rl.limit, rl.window.Seconds()).Result()
	if err != nil {
		return false, err
	}

	return result.(int64) <= int64(rl.limit), nil
}

func (h *BotHandler) WithRateLimit(handler func(update tgbotapi.Update)) func(tgbotapi.Update) {
	return func(update tgbotapi.Update) {
		if update.Message == nil {
			return
		}

		userID := update.Message.From.ID

		allowed, err := h.rateLimiter.Allow(userID)
		if err != nil {
			zap.L().Error("Rate limit error", zap.Error(err))
			return
		}

		if !allowed {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID,
				"🚫 Слишком много запросов. Пожалуйста, подождите 1 минуту.")
			h.bot.Send(msg)
			return
		}

		handler(update)
	}
}
