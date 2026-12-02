DB_URL ?= postgres://ebayar:ebayar-dev@127.0.0.1:5435/ebayar?sslmode=disable

.PHONY: db-up db-down test lint image

db-up:      ## PostgreSQL lokal kosong; setiap test membuat schema sendiri
	docker compose up -d db

db-down:
	docker compose down -v

test:
	TEST_DATABASE_URL="$(DB_URL)" go test -race ./...

lint:
	@test -z "$$(gofmt -l .)" || (gofmt -l . && echo "run gofmt" && exit 1)
	go vet ./...

image:
	docker build -t ebayar-api:dev .
