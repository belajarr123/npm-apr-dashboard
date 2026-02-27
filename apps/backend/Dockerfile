# Stage 1: Builder
FROM golang:1.21-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

# Copy mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source
COPY . .

# ===== FIX: HAPUS baris yang menghapus file penting =====
# JANGAN hapus overview.go atau model.go!
# File-file tersebut diperlukan untuk build

# Verify structure
RUN echo "=== Checking model package ===" && \
    ls -la internal/overview/model/

# Build dengan flag production
RUN CGO_ENABLED=0 GOOS=linux go build -o main -ldflags="-s -w" ./cmd/server/main.go

# Stage 2: Runtime
FROM alpine:latest

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/main .

EXPOSE 5000

CMD ["./main"]
