# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -o nlink-server ./cmd/server

# Run stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/nlink-server .
COPY --from=builder /app/configs ./configs
COPY --from=builder /app/certs ./certs

# Expose QUIC port (UDP)
EXPOSE 8080/udp

# Run the server
CMD ["./nlink-server"]
