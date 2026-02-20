module github.com/remake/services/api-gateway

go 1.21

require (
	github.com/go-sql-driver/mysql v1.7.1
	github.com/golang/protobuf v1.5.3
	github.com/google/uuid v1.5.0
	github.com/gorilla/mux v1.8.1
	github.com/lib/pq v1.10.9
	github.com/remake/shared v0.0.0
	github.com/sirupsen/logrus v1.9.3
	github.com/rs/cors v1.10.1
	google.golang.org/grpc v1.60.1
	google.golang.org/protobuf v1.32.0
)

replace github.com/remake/shared => ../../shared
