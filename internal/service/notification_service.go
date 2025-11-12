package service

import (
	"context"
	"fmt"

	"github.com/ValeryCherneykin/vk-shop-manager/internal/config"
	"github.com/ValeryCherneykin/vk-shop-manager/internal/domain"
	"github.com/ValeryCherneykin/vk-shop-manager/internal/logger"
)

// TelegramNotifier defines the interface for Telegram notification
type TelegramNotifier interface {
	SendOrderNotification(ctx context.Context, order *domain.Order) error
}

// NotificationService handles notification logic
type NotificationService struct {
	telegramNotifier TelegramNotifier
	cfg              *config.Config
	log              *logger.Logger
}

// NewNotificationService creates a new NotificationService
func NewNotificationService(
	telegramNotifier TelegramNotifier,
	cfg *config.Config,
	log *logger.Logger,
) *NotificationService {
	return &NotificationService{
		telegramNotifier: telegramNotifier,
		cfg:              cfg,
		log:              log,
	}
}

// NotifyChiefOfOrder sends order notification to the chief via Telegram
func (s *NotificationService) NotifyChiefOfOrder(ctx context.Context, order *domain.Order) error {
	if s.telegramNotifier == nil {
		s.log.Warn("Telegram notifier not configured", nil)
		return nil
	}

	s.log.Info("Sending order notification to chief", map[string]interface{}{
		"order_id": order.ID,
		"user_id":  order.UserID,
	})

	if err := s.telegramNotifier.SendOrderNotification(ctx, order); err != nil {
		return fmt.Errorf("failed to send notification: %w", err)
	}

	return nil
}
