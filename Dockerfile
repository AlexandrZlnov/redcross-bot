FROM golang:1.24 AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o rrc-bot ./cmd/rrc-bot

FROM debian:buster-slim

WORKDIR /app

COPY --from=builder /app/rrc-bot /app/rrc-bot

COPY --from=builder /app/internal/config/config.prod.yaml /app/internal/config/config.prod.yaml

EXPOSE 8080

ENTRYPOINT [ "/app/rrc-bot" ]