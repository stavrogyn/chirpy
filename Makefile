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

test-integration:
	go test -v -tags=integration ./internal/api/...

test-api:
	TEST_DB_URL="postgres://stavrogyn:@localhost:5432/chirpy?sslmode=disable" go test -v ./internal/api
