build:
	@go build -o bin/app ./cmd

run:build
	@./bin/app

push:
	@git init
	@git add .
	@git commit -s -m"${msg}"
	@echo "pushing all files to git repository..."
	@git push

swag:
	@swag init -g cmd/main.go

create-migration:
	@migrate create -ext=sql -dir=internal/database/migrations -seq init

migrate-up-postgres:
	@if [ -z "$$POSTGRES_HOST" ] && [ -f ./.env ]; then set -a; . ./.env; set +a; fi; \
	migrate -path=internal/database/migrations \
	-database "postgres://$${POSTGRES_USER:-postgres}:$${POSTGRES_PASSWORD:-rootpassword}@$${POSTGRES_HOST:-localhost}:$${POSTGRES_PORT:-5432}/$${POSTGRES_DB:-taskflow}?sslmode=$${DB_SSL_MODE:-disable}" \
	-verbose up

migrate-postgres-up: migrate-up-postgres


migrate-down-postgres:
	@if [ -z "$$POSTGRES_HOST" ] && [ -f ./.env ]; then set -a; . ./.env; set +a; fi; \
	migrate -path=internal/database/migrations \
	-database "postgres://$${POSTGRES_USER:-postgres}:$${POSTGRES_PASSWORD:-rootpassword}@$${POSTGRES_HOST:-localhost}:$${POSTGRES_PORT:-5432}/$${POSTGRES_DB:-taskflow}?sslmode=$${DB_SSL_MODE:-disable}" \
	-verbose down

migrate-reset:
	@if [ -z "$$POSTGRES_HOST" ] && [ -f ./.env ]; then set -a; . ./.env; set +a; fi; \
	migrate -path internal/database/migrations \
	-database "postgres://$${POSTGRES_USER:-postgres}:$${POSTGRES_PASSWORD:-rootpassword}@$${POSTGRES_HOST:-localhost}:$${POSTGRES_PORT:-5432}/$${POSTGRES_DB:-taskflow}?sslmode=$${DB_SSL_MODE:-disable}" \
	force $(VERSION)

migrate-drop:
	@if [ -z "$$POSTGRES_HOST" ] && [ -f ./.env ]; then set -a; . ./.env; set +a; fi; \
	migrate -path internal/database/migrations \
	-database "postgres://$${POSTGRES_USER:-postgres}:$${POSTGRES_PASSWORD:-rootpassword}@$${POSTGRES_HOST:-localhost}:$${POSTGRES_PORT:-5432}/$${POSTGRES_DB:-taskflow}?sslmode=$${DB_SSL_MODE:-disable}" \
	drop -f