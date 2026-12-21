# Build stage
FROM golang:1.27.5-alpine AS builder

WORKDIR /src

# Cache dependencies first
COPY go.mod ./
RUN go mod download

# Copy source and build static binary
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/missing_bird_images .

# Runtime stage
FROM alpine:latest

# Needed if your fetch package makes outbound HTTPS requests
RUN apk --no-cache add ca-certificates

COPY --from=builder /bin/missing_bird_images /usr/local/bin/missing_bird_images

EXPOSE 9090

ENTRYPOINT ["missing_bird_images"]
