package vk

import (
	"fmt"
	"strings"

	"github.com/ValeryCherneykin/vk-shop-manager/internal/config"
	"github.com/ValeryCherneykin/vk-shop-manager/internal/domain"
)

// MessageFactory creates formatted messages (Factory pattern)
type MessageFactory struct {
	cfg *config.Config
}

// NewMessageFactory creates a new MessageFactory
func NewMessageFactory(cfg *config.Config) *MessageFactory {
	return &MessageFactory{
		cfg: cfg,
	}
}

// CreateGreetingMessage creates a greeting message
func (f *MessageFactory) CreateGreetingMessage() string {
	return strings.ReplaceAll(
		f.cfg.Messages.VK.Greeting.Text,
		"{{.ShopName}}",
		f.cfg.Shop.Name,
	)
}

// CreateItemSelectedMessage creates item selected message
func (f *MessageFactory) CreateItemSelectedMessage(item *domain.Item) string {
	// Create item info
	itemInfo := f.createItemInfoMessage(item)

	// Create rules message
	rulesText := strings.ReplaceAll(
		f.cfg.Messages.VK.Agreement.RulesText,
		"{{.RulesURL}}",
		f.cfg.Shop.RulesURL,
	)
	rulesText = strings.ReplaceAll(
		rulesText,
		"{{.AgreementButton}}",
		f.cfg.Messages.VK.Agreement.Button,
	)

	if itemInfo != "" {
		return fmt.Sprintf("%s\n\n%s", itemInfo, rulesText)
	}

	return fmt.Sprintf("%s\n\n%s", f.cfg.Messages.VK.Item.GoodChoice, rulesText)
}

// createItemInfoMessage creates item info message
func (f *MessageFactory) createItemInfoMessage(item *domain.Item) string {
	if item == nil {
		return ""
	}

	msg := f.cfg.Messages.VK.Item.SelectedTemplate
	msg = strings.ReplaceAll(msg, "{{.Title}}", item.Title)
	msg = strings.ReplaceAll(msg, "{{.Price}}", item.Price)

	return msg
}

// CreatePrepaymentInstructions creates prepayment instructions message
func (f *MessageFactory) CreatePrepaymentInstructions() string {
	msg := f.cfg.Messages.VK.Prepayment.Instructions
	msg = strings.ReplaceAll(msg, "{{.Amount}}", fmt.Sprintf("%d", f.cfg.Shop.PrepaymentAmount))
	msg = strings.ReplaceAll(msg, "{{.Currency}}", f.cfg.Shop.PrepaymentCurrency)
	msg = strings.ReplaceAll(msg, "{{.PaymentButton}}", f.cfg.Messages.VK.Prepayment.ButtonPaid)

	return msg
}

// CreateQRCaption creates QR code caption
func (f *MessageFactory) CreateQRCaption() string {
	msg := f.cfg.Messages.VK.Prepayment.QRCaption
	msg = strings.ReplaceAll(msg, "{{.Amount}}", fmt.Sprintf("%d", f.cfg.Shop.PrepaymentAmount))
	msg = strings.ReplaceAll(msg, "{{.Currency}}", f.cfg.Shop.PrepaymentCurrency)

	return msg
}

// CreatePaymentConfirmationPrompt creates payment confirmation prompt
func (f *MessageFactory) CreatePaymentConfirmationPrompt() string {
	msg := f.cfg.Messages.VK.Prepayment.ConfirmationPrompt
	msg = strings.ReplaceAll(msg, "{{.PaymentButton}}", f.cfg.Messages.VK.Prepayment.ButtonPaid)

	return msg
}
