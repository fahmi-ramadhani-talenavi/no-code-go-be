# Build stage for Form Service
FROM golang:1.21-alpine AS form-service-builder

WORKDIR /build

# Install dependencies
RUN apk add --no-cache git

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

# Build
WORKDIR /build/services/form-service
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/

# Build stage for Reporting Service
FROM golang:1.21-alpine AS reporting-service-builder

WORKDIR /build

RUN apk add --no-cache git

COPY go.mod ./
COPY shared/go.mod ./shared/
COPY services/reporting-service/go.mod ./services/reporting-service/

RUN cd shared && go mod download
RUN cd services/reporting-service && go mod download

COPY shared ./shared
COPY proto ./proto
COPY services/reporting-service ./services/reporting-service

WORKDIR /build/services/reporting-service
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/

# Build stage for API Gateway
FROM golang:1.21-alpine AS api-gateway-builder

WORKDIR /build

RUN apk add --no-cache git

COPY go.mod ./
COPY shared/go.mod ./shared/
COPY services/api-gateway/go.mod ./services/api-gateway/

RUN cd shared && go mod download
RUN cd services/api-gateway && go mod download

COPY shared ./shared
COPY proto ./proto
COPY services/api-gateway ./services/api-gateway

WORKDIR /build/services/api-gateway
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/

# Runtime stage for Form Service
FROM alpine:3.18 AS form-service
WORKDIR /app
COPY --from=form-service-builder /build/services/form-service/main .
EXPOSE 50051
CMD ["./main"]

# Runtime stage for Reporting Service
FROM alpine:3.18 AS reporting-service
WORKDIR /app
COPY --from=reporting-service-builder /build/services/reporting-service/main .
EXPOSE 50053
CMD ["./main"]

# Runtime stage for API Gateway
FROM alpine:3.18 AS api-gateway
WORKDIR /app
COPY --from=api-gateway-builder /build/services/api-gateway/main .
EXPOSE 8080
CMD ["./main"]
