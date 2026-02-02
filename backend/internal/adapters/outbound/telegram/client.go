package telegram

import (
	"context"
	"fmt"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	output "github.com/maik.proba/data_ingestify/backend/internal/ports/outbound"
)

type TelegramClient struct {
	bot    *tgbotapi.BotAPI
	chatId int64
}

// NewClient creates a new Telegram bot client
func NewTelegramClient(token string, chatId int64) (output.ITelegramBot, error) {
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, fmt.Errorf("failed to create telegram bot: %w", err)
	}

	log.Printf("Telegram bot authorized on account %s", bot.Self.UserName)

	return &TelegramClient{
		bot:    bot,
		chatId: chatId,
	}, nil
}

// SendMessage sends a text message to a specific chat
func (c *TelegramClient) SendMessage(ctx context.Context, text string) error {
	msg := tgbotapi.NewMessage(c.chatId, text)
	_, err := c.bot.Send(msg)
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}
	return nil
}

// GetUpdates retrieves pending updates from Telegram
func (c *TelegramClient) GetUpdates(ctx context.Context) error {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := c.bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message != nil {
			log.Printf("[%s] %s", update.Message.From.UserName, update.Message.Text)
		}
	}
	return nil
}

// StartPolling starts listening for updates from Telegram
func (c *TelegramClient) StartPolling(ctx context.Context) error {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := c.bot.GetUpdatesChan(u)

	go func() {
		for update := range updates {
			if update.Message != nil {
				log.Printf("[%s] %s", update.Message.From.UserName, update.Message.Text)
				// Handle the update here or pass to a handler
			}
		}
	}()

	return nil
}
