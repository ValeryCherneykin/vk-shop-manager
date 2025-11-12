package telegram

import (
	"context"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/ValeryCherneykin/vk-shop-manager/internal/config"
	"github.com/ValeryCherneykin/vk-shop-manager/internal/logger"
)

// Handler handles Telegram bot updates
type Handler struct {
	api         *tgbotapi.BotAPI
	chiefID     int64
	cfg         *config.Config
	log         *logger.Logger
}

// NewHandler creates a new Handler
func NewHandler(
	api *tgbotapi.BotAPI,
	chiefID int64,
	cfg *config.Config,
	log *logger.Logger,
) *Handler {
	return &Handler{
		api:     api,
		chiefID: chiefID,
		cfg:     cfg,
		log:     log,
	}
}

// HandleUpdate handles incoming Telegram updates
func (h *Handler) HandleUpdate(ctx context.Context, update tgbotapi.Update) {
	// Handle messages
	if update.Message != nil {
		h.handleMessage(ctx, update.Message)
		return
	}

	// Handle callback queries
	if update.CallbackQuery != nil {
		h.handleCallbackQuery(ctx, update.CallbackQuery)
		return
	}
}

// handleMessage handles incoming messages
func (h *Handler) handleMessage(ctx context.Context, message *tgbotapi.Message) {
	// Check if message is from authorized chief
	if message.From.ID != h.chiefID {
		h.log.Warn("Unauthorized access attempt", map[string]interface{}{
			"user_id":  message.From.ID,
			"username": message.From.UserName,
		})
		return
	}

	// Send main menu
	msg := tgbotapi.NewMessage(message.Chat.ID, h.cfg.Messages.Telegram.Greeting.Text)
	msg.ReplyMarkup = h.createMainMenuKeyboard()

	if _, err := h.api.Send(msg); err != nil {
		h.log.Error("Failed to send menu", map[string]interface{}{
			"chat_id": message.Chat.ID,
			"error":   err.Error(),
		})
	}
}

// handleCallbackQuery handles callback queries
func (h *Handler) handleCallbackQuery(ctx context.Context, callback *tgbotapi.CallbackQuery) {
	// Handle different callbacks
	switch callback.Data {
	case "send_vk":
		h.handleVKCallback(ctx, callback)
	case "send_twitch":
		h.handleTwitchCallback(ctx, callback)
	default:
		h.log.Warn("Unknown callback", map[string]interface{}{
			"data": callback.Data,
		})
	}

	// Answer callback to remove loading state
	answer := tgbotapi.NewCallback(callback.ID, "Обработка...")
	if _, err := h.api.Request(answer); err != nil {
		h.log.Error("Failed to answer callback", map[string]interface{}{
			"callback_id": callback.ID,
			"error":       err.Error(),
		})
	}
}

// handleVKCallback handles VK callback
func (h *Handler) handleVKCallback(ctx context.Context, callback *tgbotapi.CallbackQuery) {
	msg := tgbotapi.NewMessage(callback.Message.Chat.ID, "Эта функция пока недоступна!")

	if _, err := h.api.Send(msg); err != nil {
		h.log.Error("Failed to send VK callback response", map[string]interface{}{
			"chat_id": callback.Message.Chat.ID,
			"error":   err.Error(),
		})
	}
}

// handleTwitchCallback handles Twitch callback
func (h *Handler) handleTwitchCallback(ctx context.Context, callback *tgbotapi.CallbackQuery) {
	msg := tgbotapi.NewMessage(callback.Message.Chat.ID, "Эта функция пока недоступна!")

	if _, err := h.api.Send(msg); err != nil {
		h.log.Error("Failed to send Twitch callback response", map[string]interface{}{
			"chat_id": callback.Message.Chat.ID,
			"error":   err.Error(),
		})
	}
}

// createMainMenuKeyboard creates the main menu inline keyboard
func (h *Handler) createMainMenuKeyboard() tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(
				h.cfg.Messages.Telegram.Menu.VKButton,
				"send_vk",
			),
			tgbotapi.NewInlineKeyboardButtonData(
				h.cfg.Messages.Telegram.Menu.TwitchButton,
				"send_twitch",
			),
		),
	)
}
