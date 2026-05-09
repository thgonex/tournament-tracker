.PHONY: run rebuild clean build migrate-up migrate-down

DC=docker compose
APP_NAME=tournament-tracker
MAIN_PATH=cmd/app/main.go

include .env
export

run:
	$(DC) up

rebuild:
	$(DC) down -v
	sudo rm -rf ./out/pg_data
	$(DC) up --build -d db
	@echo "Waiting for database to initialize..."
	sleep 5
	$(DC) up --build

clean:
	docker-compose down -v

build:
	go build -o bin/$(APP_NAME) $(MAIN_PATH)

migrate-up:
	migrate -path migrations -database "postgres://$(DB_USER):$(DB_PASSWORD)@localhost:$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)" up

migrate-down:
	migrate -path migrations -database "postgres://$(DB_USER):$(DB_PASSWORD)@localhost:$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)" down 1