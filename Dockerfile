FROM golang:1.24 AS builder

WORKDIR /biild

COPY go.mod go.sum ./

RUN go mod download

RUN go install github.com/pressly/goose/v3/cmd/goose@latest

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/rrc-bot ./cmd/rrc-bot

FROM debian:bookworm-slim

RUN apt-get update && \
    apt-get install -y --no-install-recommends \
    ca-certificates \
    postgresql-client-15 && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /rrc

COPY --from=builder /bin/rrc-bot /usr/local/bin/rrc-bot

COPY --from=builder /go/bin/goose /usr/local/bin/goose

COPY --from=builder /biild/migrations /rrc/migrations

COPY --from=builder /biild/app/config.local.yaml /rrc/app/config.local.yaml
