package vk

import (
	"fmt"

	"github.com/SevereCloud/vksdk/v3/api"
	"github.com/SevereCloud/vksdk/v3/object"

	"github.com/ValeryCherneykin/vk-shop-manager/internal/config"
	"github.com/ValeryCherneykin/vk-shop-manager/internal/logger"
)

// Sender handles sending messages to VK
type Sender struct {
	api *api.VK
	cfg *config.Config
	log *logger.Logger
}

// NewSender creates a new Sender
func NewSender(api *api.VK, cfg *config.Config, log *logger.Logger) *Sender {
	return &Sender{
		api: api,
		cfg: cfg,
		log: log,
	}
}

// SendMessage sends a text message
func (s *Sender) SendMessage(peerID int, message string) error {
	params := api.Params{
		"peer_id":   peerID,
		"message":   message,
		"random_id": 0,
	}

	_, err := s.api.MessagesSend(params)
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	return nil
}

// SendMessageWithKeyboard sends a message with keyboard
func (s *Sender) SendMessageWithKeyboard(peerID int, message string, keyboard object.MessagesKeyboard) error {
	params := api.Params{
		"peer_id":   peerID,
		"message":   message,
		"keyboard":  keyboard,
		"random_id": 0,
	}

	_, err := s.api.MessagesSend(params)
	if err != nil {
		return fmt.Errorf("failed to send message with keyboard: %w", err)
	}

	return nil
}

// SendImage sends an image with caption
func (s *Sender) SendImage(peerID int, attachmentID, caption string) error {
	params := api.Params{
		"peer_id":    peerID,
		"attachment": attachmentID,
		"message":    caption,
		"random_id":  0,
	}

	_, err := s.api.MessagesSend(params)
	if err != nil {
		return fmt.Errorf("failed to send image: %w", err)
	}

	return nil
}
