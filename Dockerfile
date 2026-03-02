# syntax=docker/dockerfile:1

FROM golang:1.25-alpine AS builder
WORKDIR /src

RUN apk add --no-cache ca-certificates git

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/goagents ./cmd/goagents

FROM alpine:3.21
WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -H -u 10001 appuser

COPY --from=builder /out/goagents /app/goagents
COPY config.yaml /app/config.yaml

ENV CONFIG_PATH=/app/config.yaml
EXPOSE 8080

USER appuser
ENTRYPOINT ["/app/goagents"]
