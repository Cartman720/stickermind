# syntax=docker/dockerfile:1

FROM golang:1.25-alpine AS builder
WORKDIR /app

# Dependencies for swag and building
RUN apk add --no-cache git

# Install swag CLI for generating Swagger docs
RUN go install github.com/swaggo/swag/cmd/swag@latest

# Cache modules first
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Generate Swagger (non-fatal if docs already exist or swag not needed)
RUN $(go env GOPATH)/bin/swag init --parseDependency --parseInternal || true

# Build binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/app .

FROM gcr.io/distroless/base-debian12
WORKDIR /app

COPY --from=builder /out/app /app/app

ENV PORT=8080
EXPOSE 8080

USER nonroot:nonroot
ENTRYPOINT ["/app/api"]


