include .env
export $(shell sed 's/=.*//' .env)

migration-up:
	goose -dir sql/schema postgres "$(DB_URL)" up

migration-down:
	goose -dir sql/schema postgres "$(DB_URL)" down

gen:
	sqlc generate

test:
	go test -v ./...
