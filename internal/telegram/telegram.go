package telegram

import (
	"context"
	"errors"
	"os"
	"strconv"
	"tgcon/pkg/logger"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// StartBotWithContext запускает Telegram бота и возвращает его username
func StartBotWithContext(ctx context.Context) (string, error) {
	token := os.Getenv("TG_API_TOKEN")
	if token == "" {
		return "", errors.New("TG_API_TOKEN не установлен")
	}

	adminStr := os.Getenv("ADMIN_CHAT_ID")
	var adminID int64
	if adminStr != "" {
		if id, err := strconv.ParseInt(adminStr, 10, 64); err == nil {
			adminID = id
		}
	}

	const maxAttempts = 3
	var username string
	var lastErr error

	// НЕ выводим здесь [WAIT] и [OK], это делает app.go

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		bot, err := tgbotapi.NewBotAPI(token)
		if err != nil {
			lastErr = err
			logger.WarnPrintf("Ошибка подключения к Telegram API (попытка %d/%d): %v", attempt, maxAttempts, err)
		} else {
			bot.Debug = false

			user, err := bot.GetMe()
			if err != nil {
				lastErr = err
				logger.WarnPrintf("Ошибка подключения к Telegram API (попытка %d/%d): %v", attempt, maxAttempts, err)
			} else {
				username = user.UserName

				// Отправляем стартовое сообщение админу
				if adminID != 0 {
					msg := tgbotapi.NewMessage(adminID, "🤖 Бот запущен.\nВремя запуска: "+time.Now().Format("2006-01-02 15:04:05"))
					if _, err := bot.Send(msg); err != nil {
						logger.ErrorPrintf("Не удалось отправить стартовое сообщение: %v", err)
					}
				}

				// Запускаем обработчик апдейтов в горутине
				go func() {
					u := tgbotapi.NewUpdate(0)
					u.Timeout = 60
					updates := bot.GetUpdatesChan(u)
					for update := range updates {
						_ = update // сюда свою логику обработки апдейтов
					}
				}()

				return username, nil
			}
		}

		// Ждём перед следующей попыткой
		if attempt < maxAttempts {
			time.Sleep(5 * time.Second)
		}
	}

	return "", lastErr
}
