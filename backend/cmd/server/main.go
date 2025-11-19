package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/maik.proba/data_ingestify/backend/internal/adapters/inbound/http"
)

func main() {
	// Load .env file
	if err := godotenv.Load(".env"); err != nil {
		log.Println("No .env file found, using defaults")
	}

	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	port, exists := os.LookupEnv("PORT")
	if !exists {
		port = "8080"
		log.Printf("using default port %s", port)
	}

	log.Printf("Starting server on port %s... :)", port)

	router := http.NewRouter()
	if err := router.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
