FROM golang:1.23.3-alpine AS builder
RUN apk add --no-cache git
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o thread-service ./cmd/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates netcat-openbsd

WORKDIR /app
COPY --from=builder /app/thread-service .
CMD ["./thread-service"]
