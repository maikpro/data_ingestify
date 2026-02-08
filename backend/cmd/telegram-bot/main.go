package main

import (
	"log"

	"github.com/maik.proba/data_ingestify/backend/internal/adapters/outbound/database"
	"github.com/maik.proba/data_ingestify/backend/internal/adapters/outbound/gmail"
	"github.com/maik.proba/data_ingestify/backend/internal/application/services"
	"github.com/maik.proba/data_ingestify/backend/internal/config"
)

func main() {
	log.Println("Starting DataIngestify Telegram Bot...")
	cfg := config.Load()

	if cfg.TelegramBotToken == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN is required")
	}

	db, err := database.NewPostgresDB(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	transactionRepo := database.NewTransactionRepository(db.DB)
	storeRepo := database.NewStoreRepository(db.DB)

	transactionService := services.NewTransactionService(transactionRepo, storeRepo)

	gmailClient, err := gmail.NewGmailClient(cfg.GmailCredentials, cfg.GmailToken)
	if err != nil {
		log.Printf("Warning: Gmail client initialization failed: %v", err)
		log.Println("The bot will not be able to fetch emails from Gmail.")
		log.Println("Please set up Gmail API credentials (see TELEGRAM_BOT_SETUP.md)")
		log.Printf("Credentials file: %s", cfg.GmailCredentials)
		log.Printf("Token file: %s", cfg.GmailToken)
	}

	botService, err := services.NewTelegramBotService(
		cfg.TelegramBotToken,
		cfg.TelegramChatId,
		gmailClient,
		transactionService,
		storeRepo,
		cfg.PythonServiceURL,
	)
	if err != nil {
		log.Fatalf("Failed to create Telegram bot: %v", err)
	}

	log.Println("Telegram bot is running! Send /start to begin.")
	botService.Run()
}
