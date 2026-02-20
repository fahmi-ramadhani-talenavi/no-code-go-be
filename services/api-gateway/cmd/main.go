package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/remake/services/api-gateway/internal/grpc-client"
	"github.com/remake/services/api-gateway/internal/handler"
	"github.com/remake/shared/config"
	"github.com/rs/cors"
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
		"service": "api-gateway",
		"version": "1.0.0",
	}).Info("starting api-gateway")

	// Connect to gRPC services
	formAddr := getEnv("FORM_SERVICE_ADDR", "localhost:50051")
	submissionAddr := getEnv("SUBMISSION_SERVICE_ADDR", "localhost:50051")
	reportingAddr := getEnv("REPORTING_SERVICE_ADDR", "localhost:50053")

	clients, err := grpcclient.NewGRPCClients(formAddr, submissionAddr, reportingAddr)
	if err != nil {
		logger.WithError(err).Fatal("failed to connect to gRPC services")
	}
	defer clients.Close()

	logger.WithFields(logrus.Fields{
		"form_service":      formAddr,
		"submission_service": submissionAddr,
		"reporting_service":  reportingAddr,
	}).Info("connected to gRPC services")

	// Create router
	router := handler.NewRouter(logger, clients)
	router.Setup()

	// Setup CORS
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	})

	handlerWithCORS := c.Handler(router)

	// Create HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      handlerWithCORS,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// Start server in goroutine
	go func() {
		logger.WithField("port", cfg.Server.Port).Info("starting HTTP server")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.WithError(err).Fatal("failed to start HTTP server")
		}
	}()

	logger.Info("api-gateway is ready")

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.WithError(err).Error("server forced to shutdown")
	}

	logger.Info("server stopped")
}

// getEnv gets environment variable with default value
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
