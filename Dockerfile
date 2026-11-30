
# Stage 1: Build the Go application
FROM golang:1.27.3-alpine AS builder

WORKDIR /app

# Download dependencies first for Docker layer caching.
COPY go.mod go.sum ./
RUN go mod download

# Copy backend source code.
COPY back_end/ ./back_end/

# Compile the backend.
RUN CGO_ENABLED=0 GOOS=linux go build \
    -o /app/squirm-server ./back_end

# Stage 2: Runtime container
FROM alpine:3.22

WORKDIR /app

# Install CA certificates for Cognito HTTPS requests
# and PostgreSQL TLS connections.
RUN apk add --no-cache ca-certificates

# Copy only the compiled backend.
COPY --from=builder /app/squirm-server ./squirm-server

EXPOSE 8000

CMD ["./squirm-server"]
