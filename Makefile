.PHONY: up down down-clean logs ps build refresh-stations test fmt tidy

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
