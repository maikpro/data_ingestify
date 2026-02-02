package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port             string
	DatabaseURL      string
	TelegramBotToken string
	TelegramChatId   string
	PythonServiceURL string
	GinMode          string
	GmailCredentials string
	GmailToken       string
}

func Load() *Config {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	return &Config{
		Port:             getEnv("PORT", "8080"),
		DatabaseURL:      getEnv("DATABASE_URL", ""),
		TelegramBotToken: getEnv("TELEGRAM_BOT_TOKEN", ""),
		TelegramChatId:   getEnv("TELEGRAM_CHAT_ID", ""),
		PythonServiceURL: getEnv("PYTHON_SERVICE_URL", "http://localhost:5000"),
		GinMode:          getEnv("GIN_MODE", "debug"),
		GmailCredentials: getEnv("GMAIL_CREDENTIALS_FILE", "credentials.json"),
		GmailToken:       getEnv("GMAIL_TOKEN_FILE", "token.json"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
