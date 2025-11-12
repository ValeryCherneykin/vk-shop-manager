package app

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/ValeryCherneykin/vk-shop-manager/internal/bot/telegram"
	"github.com/ValeryCherneykin/vk-shop-manager/internal/bot/vk"
	"github.com/ValeryCherneykin/vk-shop-manager/internal/config"
	"github.com/ValeryCherneykin/vk-shop-manager/internal/logger"
	"github.com/ValeryCherneykin/vk-shop-manager/internal/repository"
	"github.com/ValeryCherneykin/vk-shop-manager/internal/service"
)

// App represents the application
type App struct {
	cfg         *config.Config
	log         *logger.Logger
	vkBot       *vk.Bot
	telegramBot *telegram.Bot
	wg          sync.WaitGroup
}

// New creates a new application instance
func New(cfg *config.Config, log *logger.Logger) (*App, error) {
	// Initialize repositories
	sessionRepo := repository.NewInMemorySessionRepository()

	// Initialize Telegram bot first (needed for notifications)
	telegramBot, err := telegram.NewBot(cfg, log)
	if err != nil {
		return nil, fmt.Errorf("failed to create telegram bot: %w", err)
	}

	// Initialize services
	notificationSvc := service.NewNotificationService(telegramBot, cfg, log)
	orderService := service.NewOrderService(sessionRepo, notificationSvc, cfg, log)

	// Initialize VK bot
	vkBot, err := vk.NewBot(cfg, orderService, log)
	if err != nil {
		return nil, fmt.Errorf("failed to create vk bot: %w", err)
	}

	return &App{
		cfg:         cfg,
		log:         log,
		vkBot:       vkBot,
		telegramBot: telegramBot,
	}, nil
}

// Run starts the application
func (a *App) Run(ctx context.Context) error {
	a.log.Info("Starting application", map[string]interface{}{
		"app":     a.cfg.App.Name,
		"version": a.cfg.App.Version,
		"env":     a.cfg.App.Environment,
	})

	// Create error channel
	errChan := make(chan error, 2)

	// Start VK bot
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		a.log.Info("Starting VK bot", nil)

		if err := a.vkBot.Start(); err != nil {
			errChan <- fmt.Errorf("vk bot error: %w", err)
		}
	}()

	// Start Telegram bot
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		a.log.Info("Starting Telegram bot", nil)

		if err := a.telegramBot.Start(); err != nil {
			errChan <- fmt.Errorf("telegram bot error: %w", err)
		}
	}()

	// Wait for context cancellation or error
	select {
	case <-ctx.Done():
		a.log.Info("Context cancelled, initiating shutdown", nil)
		return a.Shutdown(ctx)
	case err := <-errChan:
		a.log.Error("Bot error occurred", map[string]interface{}{
			"error": err.Error(),
		})
		return err
	}
}

// Shutdown gracefully shuts down the application
func (a *App) Shutdown(ctx context.Context) error {
	a.log.Info("Shutting down application", nil)

	// Create shutdown context with timeout
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		time.Duration(a.cfg.Shutdown.TimeoutSeconds)*time.Second,
	)
	defer cancel()

	// Create error channel for shutdown errors
	errChan := make(chan error, 2)

	// Stop VK bot
	go func() {
		if err := a.vkBot.Stop(shutdownCtx); err != nil {
			errChan <- fmt.Errorf("failed to stop vk bot: %w", err)
		}
	}()

	// Stop Telegram bot
	go func() {
		if err := a.telegramBot.Stop(shutdownCtx); err != nil {
			errChan <- fmt.Errorf("failed to stop telegram bot: %w", err)
		}
	}()

	// Wait for all goroutines to finish or timeout
	done := make(chan struct{})
	go func() {
		a.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		a.log.Info("Application shut down successfully", nil)
		return nil
	case <-shutdownCtx.Done():
		a.log.Warn("Shutdown timeout exceeded", nil)
		return fmt.Errorf("shutdown timeout exceeded")
	case err := <-errChan:
		return err
	}
}
