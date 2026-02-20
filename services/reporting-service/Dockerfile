FROM golang:1.21-alpine AS builder

WORKDIR /build

# Install dependencies
RUN apk add --no-cache git protoc protobuf

COPY go.mod ./
COPY shared/go.mod ./shared/
COPY services/reporting-service/go.mod ./services/reporting-service/

RUN cd shared && go mod download
RUN cd services/reporting-service && go mod download

COPY shared ./shared
COPY proto ./proto
COPY services/reporting-service ./services/reporting-service

# Generate protobuf
RUN protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    proto/*.proto

WORKDIR /build/services/reporting-service
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/

FROM alpine:3.18

WORKDIR /app

RUN apk --no-cache add ca-certificates

COPY --from=builder /build/services/reporting-service/main .

EXPOSE 50053

CMD ["./main"]
