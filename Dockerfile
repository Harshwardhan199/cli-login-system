# Stage 1: Build the Go application binary
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Install git and build dependencies
RUN apk add --no-cache git

# Copy dependency files and download Go modules
COPY go.mod go.sum ./
RUN go mod download

# Copy application source code
COPY . .

# Build statically linked application binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o cli-login-system main.go

# Stage 2: Minimal runtime image
FROM alpine:3.20

WORKDIR /app

# Install ca-certificates and tzdata for TLS & time zone support
RUN apk --no-cache add ca-certificates tzdata

# Copy binary and configuration from builder stage
COPY --from=builder /app/cli-login-system .
COPY --from=builder /app/.env .

# Set default execution command
CMD ["./cli-login-system"]
