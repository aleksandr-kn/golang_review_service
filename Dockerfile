# Build stage
FROM golang:1.24-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
ENV GOTOOLCHAIN=auto
RUN go mod download

COPY . .
RUN go build -o review-service ./cmd/

# Runtime stage
FROM alpine:3.21
WORKDIR /app
COPY --from=builder /app/review-service .
CMD ["./review-service"]
