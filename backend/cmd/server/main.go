package main

import (
	"log"
	"net/http"

	"github.com/maik.proba/data_ingestify/backend/internal/adapters/inbound/api"
	"github.com/maik.proba/data_ingestify/backend/internal/adapters/outbound/database"
	"github.com/maik.proba/data_ingestify/backend/internal/application/services"
	"github.com/maik.proba/data_ingestify/backend/internal/config"
)

func main() {
	// Load configuration
	cfg := config.Load()

	log.Println("Starting DataIngestify Backend...")

	// Initialize database
	db, err := database.NewPostgresDB(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize repositories
	transactionRepo := database.NewTransactionRepository(db.DB)
	storeRepo := database.NewStoreRepository(db.DB)
	analyticsRepo := database.NewAnalyticsRepository(db.DB)

	// Initialize services
	transactionService := services.NewTransactionService(transactionRepo, storeRepo)

	// Initialize handlers
	handler := api.NewHandler(transactionService)
	analyticsHandler := api.NewAnalyticsHandler(analyticsRepo)

	// Setup router
	router := api.NewRouter(handler, analyticsHandler)

	// Start server
	addr := ":" + cfg.Port
	log.Printf("Server starting on %s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
