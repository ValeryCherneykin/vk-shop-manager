package service

import (
	"context"
	"fmt"

	"github.com/ValeryCherneykin/vk-shop-manager/internal/config"
	"github.com/ValeryCherneykin/vk-shop-manager/internal/domain"
	"github.com/ValeryCherneykin/vk-shop-manager/internal/logger"
	"github.com/ValeryCherneykin/vk-shop-manager/internal/repository"
)

// OrderService handles order-related business logic
type OrderService struct {
	sessionRepo        repository.SessionRepository
	notificationSvc    *NotificationService
	cfg                *config.Config
	log                *logger.Logger
}

// NewOrderService creates a new OrderService
func NewOrderService(
	sessionRepo repository.SessionRepository,
	notificationSvc *NotificationService,
	cfg *config.Config,
	log *logger.Logger,
) *OrderService {
	return &OrderService{
		sessionRepo:     sessionRepo,
		notificationSvc: notificationSvc,
		cfg:             cfg,
		log:             log,
	}
}

// CreateOrder creates a new order from a session
func (s *OrderService) CreateOrder(ctx context.Context, userID int) (*domain.Order, error) {
	// Get user session
	session, err := s.sessionRepo.Get(userID)
	if err != nil {
		s.log.Error("Failed to get session", map[string]interface{}{
			"user_id": userID,
			"error":   err.Error(),
		})
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Get selected item
	item := session.GetSelectedItem()
	if item == nil {
		return nil, fmt.Errorf("no item selected")
	}

	// Create order
	order := domain.NewOrder(
		userID,
		item,
		s.cfg.Shop.PrepaymentAmount,
		s.cfg.Shop.PrepaymentCurrency,
	)

	s.log.Info("Order created", map[string]interface{}{
		"order_id": order.ID,
		"user_id":  userID,
		"item":     item.Title,
	})

	return order, nil
}

// ProcessPrepayment processes prepayment confirmation
func (s *OrderService) ProcessPrepayment(ctx context.Context, order *domain.Order) error {
	// Mark order as paid
	order.MarkPrepaymentPaid()

	s.log.Info("Prepayment processed", map[string]interface{}{
		"order_id": order.ID,
		"user_id":  order.UserID,
	})

	// Notify chief via Telegram
	if err := s.notificationSvc.NotifyChiefOfOrder(ctx, order); err != nil {
		s.log.Error("Failed to notify chief", map[string]interface{}{
			"order_id": order.ID,
			"error":    err.Error(),
		})
		return fmt.Errorf("failed to notify chief: %w", err)
	}

	return nil
}

// GetUserState retrieves the current user state
func (s *OrderService) GetUserState(userID int) (domain.State, error) {
	session, err := s.sessionRepo.Get(userID)
	if err != nil {
		return "", err
	}
	return session.State, nil
}

// UpdateUserState updates the user's conversation state
func (s *OrderService) UpdateUserState(userID int, state domain.State) error {
	return s.sessionRepo.UpdateState(userID, state)
}

// SaveSelectedItem saves the selected item to the user's session
func (s *OrderService) SaveSelectedItem(userID int, item *domain.Item) error {
	session, err := s.sessionRepo.Get(userID)
	if err != nil {
		return err
	}

	session.SetSelectedItem(item)
	return s.sessionRepo.Save(session)
}
