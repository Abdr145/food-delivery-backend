DB_URL ?= postgres://postgres:postgres@localhost:5432/food_delivery?sslmode=disable

migrate-up:
	migrate -path db/migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path db/migrations -database "$(DB_URL)" down 1

migrate-create:
	migrate create -ext sql -dir db/migrations -seq $(name)

migrate-version:
	migrate -path db/migrations -database "$(DB_URL)" version

migrate-force:
	migrate -path db/migrations -database "$(DB_URL)" force $(version)

test:
	go test ./...
