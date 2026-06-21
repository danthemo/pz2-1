# Stage 1: Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /build

COPY go.mod go.sum ./

RUN go mod download

COPY . .

# Build the statically-linked Go binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o server ./cmd/server

# Stage 2: Runtime stage
FROM alpine:3.20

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
