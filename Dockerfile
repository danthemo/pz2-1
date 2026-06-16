# Stage 1: Build stage
FROM golang:1.25-alpine AS builder

# Set the working directory inside the container
WORKDIR /build

# Copy go.mod and go.sum files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the entire source code
COPY . .

# Build the statically-linked Go binary
# CGO_ENABLED=0 removes C dynamic dependencies, making it suitable for minimal base images
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o server ./cmd/server

# Stage 2: Runtime stage
FROM alpine:3.20

# Install runtime dependencies (ca-certificates for external TLS, tzdata for timezones)
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

# Copy the compiled binary from the builder stage
COPY --from=builder /build/server .

# Copy HTML templates
COPY templates/ templates/

# Expose the HTTPS port
EXPOSE 8443

# Command to run the executable
CMD ["./server"]
