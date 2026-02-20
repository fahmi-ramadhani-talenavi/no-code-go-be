FROM golang:1.21-alpine AS builder

WORKDIR /build

RUN apk add --no-cache git protoc protobuf

COPY go.mod ./
COPY shared/go.mod ./shared/
COPY services/api-gateway/go.mod ./services/api-gateway/

RUN cd shared && go mod download
RUN cd services/api-gateway && go mod download

COPY shared ./shared
COPY proto ./proto
COPY services/api-gateway ./services/api-gateway

RUN protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    proto/*.proto

WORKDIR /build/services/api-gateway
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/

FROM alpine:3.18

WORKDIR /app

RUN apk --no-cache add ca-certificates

COPY --from=builder /build/services/api-gateway/main .

EXPOSE 8080

CMD ["./main"]
