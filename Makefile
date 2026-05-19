.PHONY: init all up down down-clean logs ps build refresh-stations test fmt tidy

init:
	@test -f .env || cp .env.dist .env
	@echo "✓ .env ready — fill in TELEGRAM_TOKEN and YANDEX_API_KEY before 'make up'"

all: init up refresh-stations

up:
	docker compose up -d --build

down:
	docker compose down

down-clean:
	docker compose down -v

logs:
	docker compose logs -f --tail=100

ps:
	docker compose ps

build:
	docker compose build

refresh-stations:
	docker compose --profile refresh run --rm stations-refresher

test:
	go test ./...

fmt:
	gofmt -w .

tidy:
	go mod tidy
