.PHONY: help up down logs restart build clean test backend-test frontend-dev backend-dev telegram-bot

help:
	@echo "DataIngestify - Available commands:"
	@echo ""
	@echo "Docker commands:"
	@echo "  make up          - Start all services with Docker Compose"
	@echo "  make down        - Stop all services"
	@echo "  make logs        - View logs from all services"
	@echo "  make restart     - Restart all services"
	@echo "  make build       - Build Docker images"
	@echo ""
	@echo "Development commands:"
	@echo "  make backend-dev - Run backend locally (requires Go)"
	@echo "  make frontend-dev- Run frontend locally (requires Node.js)"
	@echo "  make backend-test- Run backend tests"
	@echo "  make telegram-bot- Run Telegram bot (requires token & Gmail setup)"
	@echo ""
	@echo "Utility commands:"
	@echo "  make clean       - Remove built binaries and containers"

# Docker commands
up:
	docker-compose up -d --build

down:
	docker-compose down

logs:
	docker-compose logs -f

restart:
	docker-compose restart

build:
	docker-compose build

# Development commands
backend-dev:
	docker-compose -f docker-compose-dev.yml up -d
	cd backend && go run cmd/server/main.go

frontend-dev:
	cd frontend && npm run dev

backend-test:
	cd backend && go test ./...

telegram-bot:
	cd backend && go run cmd/telegram-bot/main.go

# Utility commands
clean:
	docker-compose down -v
	rm -rf bin/
	rm -rf frontend/node_modules
	rm -rf frontend/.svelte-kit
