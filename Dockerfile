# Start from the official Golang image
FROM golang:1.25.5-alpine as builder

WORKDIR /app

# Copy dependency files first (better caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY . .
RUN go build -o server main.go

# Start a fresh, small image for production
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/server .

# Run the binary
CMD ["./server"]
