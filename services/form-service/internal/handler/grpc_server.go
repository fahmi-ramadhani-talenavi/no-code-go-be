package handler

import (
	"fmt"
	"net"

	"github.com/remake/services/form-service/internal/service"
	"github.com/remake/shared/pb"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
)

// GRPCServer wraps the gRPC server
type GRPCServer struct {
	server *grpc.Server
	logger *logrus.Logger
}

// NewGRPCServer creates a new gRPC server
func NewGRPCServer(logger *logrus.Logger) *GRPCServer {
	return &GRPCServer{
		logger: logger,
	}
}

// Start starts the gRPC server
func (s *GRPCServer) Start(port int, formService *service.FormService, submissionService *service.SubmissionService) error {
	s.server = grpc.NewServer()

	// Register services
	pb.RegisterFormServiceServer(s.server, formService)
	pb.RegisterSubmissionServiceServer(s.server, submissionService)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return err
	}

	s.logger.WithField("port", port).Info("starting gRPC server")

	return s.server.Serve(lis)
}

// Stop stops the gRPC server
func (s *GRPCServer) Stop() {
	if s.server != nil {
		s.server.GracefulStop()
	}
}
