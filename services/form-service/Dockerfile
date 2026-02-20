FROM golang:1.21-alpine AS builder

WORKDIR /build

# Install dependencies
RUN apk add --no-cache git protoc protobuf

# Copy go mod files
COPY go.mod ./
COPY shared/go.mod ./shared/
COPY services/form-service/go.mod ./services/form-service/

# Download dependencies
RUN cd shared && go mod download
RUN cd services/form-service && go mod download

# Copy source code
COPY shared ./shared
COPY proto ./proto
COPY services/form-service ./services/form-service

# Generate protobuf
RUN protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    proto/*.proto

# Build
WORKDIR /build/services/form-service
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/

# Runtime stage
FROM alpine:3.18

WORKDIR /app

# Install ca-certificates for HTTPS
RUN apk --no-cache add ca-certificates

COPY --from=builder /build/services/form-service/main .

EXPOSE 50051

CMD ["./main"]
