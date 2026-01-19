FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY main.go .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o url-shortener .

FROM alpine:latest


WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /app/url-shortener .

# Expose port 8080
EXPOSE 8080

# Run the application
CMD ["./url-shortener"]