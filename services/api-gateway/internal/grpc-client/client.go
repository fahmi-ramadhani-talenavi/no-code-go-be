package grpcclient

import (
	"fmt"

	"github.com/remake/shared/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// GRPCClients holds all gRPC client connections
type GRPCClients struct {
	FormService       pb.FormServiceClient
	SubmissionService pb.SubmissionServiceClient
	ReportingService  pb.ReportingServiceClient
	formConn          *grpc.ClientConn
	submissionConn    *grpc.ClientConn
	reportingConn     *grpc.ClientConn
}

// NewGRPCClients creates new gRPC client connections
func NewGRPCClients(formAddr, submissionAddr, reportingAddr string) (*GRPCClients, error) {
	clients := &GRPCClients{}

	// Connect to Form Service
	formConn, err := grpc.Dial(formAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to form service: %w", err)
	}
	clients.formConn = formConn
	clients.FormService = pb.NewFormServiceClient(formConn)

	// Connect to Submission Service
	submissionConn, err := grpc.Dial(submissionAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		clients.formConn.Close()
		return nil, fmt.Errorf("failed to connect to submission service: %w", err)
	}
	clients.submissionConn = submissionConn
	clients.SubmissionService = pb.NewSubmissionServiceClient(submissionConn)

	// Connect to Reporting Service
	reportingConn, err := grpc.Dial(reportingAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		clients.formConn.Close()
		clients.submissionConn.Close()
		return nil, fmt.Errorf("failed to connect to reporting service: %w", err)
	}
	clients.reportingConn = reportingConn
	clients.ReportingService = pb.NewReportingServiceClient(reportingConn)

	return clients, nil
}

// Close closes all gRPC connections
func (c *GRPCClients) Close() {
	if c.formConn != nil {
		c.formConn.Close()
	}
	if c.submissionConn != nil {
		c.submissionConn.Close()
	}
	if c.reportingConn != nil {
		c.reportingConn.Close()
	}
}
