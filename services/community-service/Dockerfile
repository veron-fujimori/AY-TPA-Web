FROM golang:1.23.3-alpine AS builder
RUN apk add --no-cache git
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o community-service ./cmd/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates netcat-openbsd

WORKDIR /app
COPY --from=builder /app/community-service .
CMD ["./community-service"]