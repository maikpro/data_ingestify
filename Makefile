.PHONY: run build test clean help

help:
	@echo "Available commands:"
	@echo "  make run    - Run the server"
	@echo "  make build  - Build the server binary"
	@echo "  make test   - Run tests"
	@echo "  make clean  - Remove built binaries"

run:
	cd backend && go run cmd/server/main.go

build:
	cd backend && go build -o ../bin/server cmd/server/main.go

test:
	cd backend && go test ./...

clean:
	rm -rf bin/
