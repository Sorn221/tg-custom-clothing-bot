.PHONY: build run test clean migrate docker-up docker-down

BINARY_NAME=telegram-bot
DOCKER_IMAGE=clothing-bot:latest

build:
	@echo "Building..."
	go build -o bin/$(BINARY_NAME) cmd/bot/main.go

run:
	@echo "Running..."
	go run cmd/bot/main.go

test:
	@echo "Testing..."
	go test ./... -v

clean:
	@echo "Cleaning..."
	rm -rf bin/
	go clean

migrate:
	@echo "Running migrations..."
	@cd migrations && for file in *.sql; do \
		echo "Applying $$file"; \
		psql $$DATABASE_URL -f $$file; \
	done

docker-build:
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE) .

docker-up:
	@echo "Starting services..."
	docker-compose up -d

docker-down:
	@echo "Stopping services..."
	docker-compose down

docker-logs:
	docker-compose logs -f bot

# Для локальной разработки с переменными окружения
dev:
	@TELEGRAM_TOKEN=your_token_here \
	AI_API_KEY=your_api_key_here \
	AI_PROVIDER=stable_diffusion \
	go run cmd/bot/main.go