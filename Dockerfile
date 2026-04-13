FROM golang:1.26.1-alpine AS base

WORKDIR /app

RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./

RUN go mod download

RUN go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest


FROM base AS build

COPY . .

COPY .env.example .env

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o app ./cmd/main.go


FROM alpine:3.20

WORKDIR /app

RUN apk add --no-cache make && adduser -D appuser && mkdir -p /app/logs && chown -R appuser:appuser /app

COPY --from=build /app/app .
COPY --from=build /go/bin/migrate /usr/local/bin/migrate
COPY --from=build /app/Makefile .
COPY --from=build /app/internal/database/migrations ./internal/database/migrations
COPY --from=build /app/.env .
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

USER appuser

EXPOSE 8080

CMD ["sh", "-c", "make migrate-postgres-up && ./app"]