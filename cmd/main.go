package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/ValeryCherneykin/vk-shop-manager/internal/app"
	"github.com/ValeryCherneykin/vk-shop-manager/internal/config"
	"github.com/ValeryCherneykin/vk-shop-manager/internal/logger"
)

func main() {
	// Load configuration
	cfg, err := config.Load("")
	if err != nil {
		panic("Failed to load configuration: " + err.Error())
	}

	// Initialize logger
	log, err := logger.New(logger.Config{
		Level:  cfg.Logging.Level,
		Format: cfg.Logging.Format,
		Output: cfg.Logging.Output,
		Path:   cfg.Logging.FilePath,
	})
	if err != nil {
		panic("Failed to initialize logger: " + err.Error())
	}

	// Create application
	application, err := app.New(cfg, log)
	if err != nil {
		log.Fatal("Failed to create application", map[string]interface{}{
			"error": err.Error(),
		})
	}

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Setup signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)

	// Run application in goroutine
	errChan := make(chan error, 1)
	go func() {
		errChan <- application.Run(ctx)
	}()

	// Wait for shutdown signal or error
	select {
	case sig := <-sigChan:
		log.Info("Received shutdown signal", map[string]interface{}{
			"signal": sig.String(),
		})
		cancel()

		// Wait for graceful shutdown
		if err := application.Shutdown(ctx); err != nil {
			log.Error("Shutdown error", map[string]interface{}{
				"error": err.Error(),
			})
			os.Exit(1)
		}

		log.Info("Application stopped gracefully", nil)

	case err := <-errChan:
		if err != nil {
			log.Fatal("Application error", map[string]interface{}{
				"error": err.Error(),
			})
		}
	}
}
