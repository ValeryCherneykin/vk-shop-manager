package vk

import (
	"context"
	"strings"

	"github.com/SevereCloud/vksdk/v3/events"

	"github.com/ValeryCherneykin/vk-shop-manager/internal/config"
	"github.com/ValeryCherneykin/vk-shop-manager/internal/domain"
	"github.com/ValeryCherneykin/vk-shop-manager/internal/logger"
	"github.com/ValeryCherneykin/vk-shop-manager/internal/service"
)

// Handler handles VK bot messages and state transitions
type Handler struct {
	orderService    *service.OrderService
	sender          *Sender
	keyboardFactory *KeyboardFactory
	messageFactory  *MessageFactory
	cfg             *config.Config
	log             *logger.Logger
}

// NewHandler creates a new Handler
func NewHandler(
	orderService *service.OrderService,
	sender *Sender,
	keyboardFactory *KeyboardFactory,
	messageFactory *MessageFactory,
	cfg *config.Config,
	log *logger.Logger,
) *Handler {
	return &Handler{
		orderService:    orderService,
		sender:          sender,
		keyboardFactory: keyboardFactory,
		messageFactory:  messageFactory,
		cfg:             cfg,
		log:             log,
	}
}

// HandleMessage handles incoming VK messages
func (h *Handler) HandleMessage(ctx context.Context, obj events.MessageNewObject) {
	text := strings.ToLower(strings.TrimSpace(obj.Message.Text))
	peerID := obj.Message.PeerID

	h.log.Debug("Received message", map[string]interface{}{
		"peer_id": peerID,
		"text":    text,
	})

	// Get current user state
	state, err := h.orderService.GetUserState(peerID)
	if err != nil {
		h.log.Error("Failed to get user state", map[string]interface{}{
			"peer_id": peerID,
			"error":   err.Error(),
		})
		return
	}

	// Check for market attachment (item selection)
	if h.hasMarketAttachment(obj) {
		h.handleItemSelection(ctx, peerID, obj)
		return
	}

	// Check for greeting messages
	if h.isGreetingMessage(text) {
		h.handleGreeting(ctx, peerID)
		return
	}

	// Handle based on state (Strategy pattern)
	switch state {
	case domain.StateWaitingForGreet:
		h.handleWaitingForGreet(ctx, peerID)
	case domain.StateGreeted:
		h.handleGreeted(ctx, peerID, text)
	case domain.StateWaitingForItemSelection:
		h.handleWaitingForItemSelection(ctx, peerID)
	case domain.StateWaitingForAgreement:
		h.handleWaitingForAgreement(ctx, peerID, text)
	case domain.StateWaitingForPrepayment:
		h.handleWaitingForPrepayment(ctx, peerID, text)
	case domain.StateWaitingForPaymentConfirmation:
		h.handleWaitingForPaymentConfirmation(ctx, peerID, text)
	default:
		h.sendUnknownMessage(ctx, peerID)
	}
}

// handleGreeting handles greeting messages
func (h *Handler) handleGreeting(ctx context.Context, peerID int) {
	message := h.messageFactory.CreateGreetingMessage()
	keyboard := h.keyboardFactory.CreateMainMenuKeyboard()

	if err := h.sender.SendMessageWithKeyboard(peerID, message, keyboard); err != nil {
		h.log.Error("Failed to send greeting", map[string]interface{}{
			"peer_id": peerID,
			"error":   err.Error(),
		})
		return
	}

	_ = h.orderService.UpdateUserState(peerID, domain.StateGreeted)
}

// handleWaitingForGreet handles waiting for greet state
func (h *Handler) handleWaitingForGreet(ctx context.Context, peerID int) {
	h.sendUnknownMessage(ctx, peerID)
}

// handleGreeted handles greeted state (main menu)
func (h *Handler) handleGreeted(ctx context.Context, peerID int, text string) {
	orderFromShopBtn := strings.ToLower(h.cfg.Messages.VK.Menu.OrderFromShop.Button)
	orderCustomBtn := strings.ToLower(h.cfg.Messages.VK.Menu.OrderCustom.Button)

	switch text {
	case orderFromShopBtn:
		h.handleOrderFromShop(ctx, peerID)
	case orderCustomBtn:
		h.handleOrderCustom(ctx, peerID)
	default:
		h.sendUnknownMessage(ctx, peerID)
	}
}

// handleOrderFromShop handles ordering from shop
func (h *Handler) handleOrderFromShop(ctx context.Context, peerID int) {
	message := h.cfg.Messages.VK.Menu.OrderFromShop.Response
	keyboard := h.keyboardFactory.CreateMarketKeyboard()

	if err := h.sender.SendMessageWithKeyboard(peerID, message, keyboard); err != nil {
		h.log.Error("Failed to send order instructions", map[string]interface{}{
			"peer_id": peerID,
			"error":   err.Error(),
		})
		return
	}

	_ = h.orderService.UpdateUserState(peerID, domain.StateWaitingForItemSelection)
}

// handleOrderCustom handles custom order
func (h *Handler) handleOrderCustom(ctx context.Context, peerID int) {
	message := h.cfg.Messages.VK.Menu.OrderCustom.Response

	if err := h.sender.SendMessage(peerID, message); err != nil {
		h.log.Error("Failed to send custom model message", map[string]interface{}{
			"peer_id": peerID,
			"error":   err.Error(),
		})
	}
}

// handleWaitingForItemSelection handles waiting for item selection state
func (h *Handler) handleWaitingForItemSelection(ctx context.Context, peerID int) {
	h.sendUnknownMessage(ctx, peerID)
}

// handleItemSelection handles item selection from market
func (h *Handler) handleItemSelection(ctx context.Context, peerID int, obj events.MessageNewObject) {
	item := h.extractMarketItem(obj)
	if item == nil {
		h.sendUnknownMessage(ctx, peerID)
		return
	}

	// Save selected item
	if err := h.orderService.SaveSelectedItem(peerID, item); err != nil {
		h.log.Error("Failed to save selected item", map[string]interface{}{
			"peer_id": peerID,
			"error":   err.Error(),
		})
		return
	}

	// Send item info and agreement prompt
	message := h.messageFactory.CreateItemSelectedMessage(item)
	keyboard := h.keyboardFactory.CreateAgreementKeyboard()

	if err := h.sender.SendMessageWithKeyboard(peerID, message, keyboard); err != nil {
		h.log.Error("Failed to send item selection", map[string]interface{}{
			"peer_id": peerID,
			"error":   err.Error(),
		})
		return
	}

	_ = h.orderService.UpdateUserState(peerID, domain.StateWaitingForAgreement)
}

// handleWaitingForAgreement handles waiting for agreement state
func (h *Handler) handleWaitingForAgreement(ctx context.Context, peerID int, text string) {
	agreementBtn := strings.ToLower(h.cfg.Messages.VK.Agreement.Button)

	if text == agreementBtn {
		h.handleAgreement(ctx, peerID)
	} else {
		h.sendUnknownMessage(ctx, peerID)
	}
}

// handleAgreement handles user agreement
func (h *Handler) handleAgreement(ctx context.Context, peerID int) {
	// Send prepayment instructions
	message := h.messageFactory.CreatePrepaymentInstructions()

	if err := h.sender.SendMessage(peerID, message); err != nil {
		h.log.Error("Failed to send prepayment instructions", map[string]interface{}{
			"peer_id": peerID,
			"error":   err.Error(),
		})
		return
	}

	// Send QR code
	qrCaption := h.messageFactory.CreateQRCaption()
	if err := h.sender.SendImage(peerID, h.cfg.Shop.QRCodeAttachment, qrCaption); err != nil {
		h.log.Error("Failed to send QR code", map[string]interface{}{
			"peer_id": peerID,
			"error":   err.Error(),
		})
		return
	}

	// Send payment confirmation button
	confirmMessage := h.messageFactory.CreatePaymentConfirmationPrompt()
	keyboard := h.keyboardFactory.CreatePaymentConfirmationKeyboard()

	if err := h.sender.SendMessageWithKeyboard(peerID, confirmMessage, keyboard); err != nil {
		h.log.Error("Failed to send payment button", map[string]interface{}{
			"peer_id": peerID,
			"error":   err.Error(),
		})
		return
	}

	_ = h.orderService.UpdateUserState(peerID, domain.StateWaitingForPaymentConfirmation)
}

// handleWaitingForPrepayment handles waiting for prepayment state
func (h *Handler) handleWaitingForPrepayment(ctx context.Context, peerID int, text string) {
	h.sendUnknownMessage(ctx, peerID)
}

// handleWaitingForPaymentConfirmation handles waiting for payment confirmation
func (h *Handler) handleWaitingForPaymentConfirmation(ctx context.Context, peerID int, text string) {
	paymentBtn := strings.ToLower(h.cfg.Messages.VK.Prepayment.ButtonPaid)

	if text == paymentBtn {
		h.handlePaymentConfirmation(ctx, peerID)
	} else {
		h.sendUnknownMessage(ctx, peerID)
	}
}

// handlePaymentConfirmation handles payment confirmation
func (h *Handler) handlePaymentConfirmation(ctx context.Context, peerID int) {
	// Create order
	order, err := h.orderService.CreateOrder(ctx, peerID)
	if err != nil {
		h.log.Error("Failed to create order", map[string]interface{}{
			"peer_id": peerID,
			"error":   err.Error(),
		})
		return
	}

	// Process prepayment (this will notify chief)
	if err := h.orderService.ProcessPrepayment(ctx, order); err != nil {
		h.log.Error("Failed to process prepayment", map[string]interface{}{
			"peer_id": peerID,
			"order_id": order.ID,
			"error":   err.Error(),
		})
	}

	// Send thank you message
	message := h.cfg.Messages.VK.Payment.ThankYou

	if err := h.sender.SendMessage(peerID, message); err != nil {
		h.log.Error("Failed to send thank you", map[string]interface{}{
			"peer_id": peerID,
			"error":   err.Error(),
		})
		return
	}

	_ = h.orderService.UpdateUserState(peerID, domain.StateGreeted)
}

// sendUnknownMessage sends unknown message
func (h *Handler) sendUnknownMessage(ctx context.Context, peerID int) {
	message := h.cfg.Messages.VK.Unknown.Text

	if err := h.sender.SendMessage(peerID, message); err != nil {
		h.log.Error("Failed to send unknown message", map[string]interface{}{
			"peer_id": peerID,
			"error":   err.Error(),
		})
	}
}

// isGreetingMessage checks if the message is a greeting
func (h *Handler) isGreetingMessage(text string) bool {
	for _, trigger := range h.cfg.Messages.VK.Greeting.Triggers {
		if text == strings.ToLower(trigger) {
			return true
		}
	}
	return false
}

// hasMarketAttachment checks if message has market attachment
func (h *Handler) hasMarketAttachment(obj events.MessageNewObject) bool {
	for _, att := range obj.Message.Attachments {
		if att.Type == "market" {
			return true
		}
	}
	return false
}

// extractMarketItem extracts item from market attachment
func (h *Handler) extractMarketItem(obj events.MessageNewObject) *domain.Item {
	for _, attachment := range obj.Message.Attachments {
		if attachment.Type == "market" {
			item := attachment.Market
			return &domain.Item{
				Title: item.Title,
				Price: item.Price.Text,
				ID:    string(rune(item.ID)),
			}
		}
	}
	return nil
}
