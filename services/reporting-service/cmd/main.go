package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/remake/services/reporting-service/internal/handler"
	"github.com/remake/services/reporting-service/internal/repository"
	"github.com/remake/services/reporting-service/internal/service"
	"github.com/remake/shared/config"
	"github.com/remake/shared/database"
	"github.com/sirupsen/logrus"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Setup logger
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})
	logger.SetLevel(logrus.InfoLevel)

	logger.WithFields(logrus.Fields{
		"service":  "reporting-service",
		"version":  "1.0.0",
		"database": cfg.Database.Driver,
	}).Info("starting reporting-service")

	// Connect to database
	db, err := database.New(cfg.Database)
	if err != nil {
		logger.WithError(err).Fatal("failed to connect to database")
	}
	defer db.Close()

	// Run migrations
	if err := db.Migrate(cfg.Database.Driver); err != nil {
		logger.WithError(err).Fatal("failed to run migrations")
	}
	logger.Info("database migrations completed")

	// Create repositories
	reportRepo := repository.NewReportRepository(db.DB)
	dashboardRepo := repository.NewDashboardRepository(db.DB)

	// Create services
	reportingService := service.NewReportingService(reportRepo, dashboardRepo, db, cfg.Database.Driver, logger)

	// Create gRPC server
	grpcServer := handler.NewGRPCServer(logger)

	// Start server in goroutine
	go func() {
		if err := grpcServer.Start(cfg.Server.GRPCPort, reportingService); err != nil {
			logger.WithError(err).Fatal("failed to start gRPC server")
		}
	}()

	logger.WithField("grpc_port", cfg.Server.GRPCPort).Info("gRPC server is running")

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server...")

	grpcServer.Stop()

	logger.Info("server stopped")
}
