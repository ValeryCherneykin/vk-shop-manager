package telegram

import (
	"context"
	"fmt"
	"strconv"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/ValeryCherneykin/vk-shop-manager/internal/config"
	"github.com/ValeryCherneykin/vk-shop-manager/internal/domain"
	"github.com/ValeryCherneykin/vk-shop-manager/internal/logger"
)

// Bot represents the Telegram bot for chief notifications
type Bot struct {
	api     *tgbotapi.BotAPI
	chiefID int64
	handler *Handler
	cfg     *config.Config
	log     *logger.Logger
	ctx     context.Context
	cancel  context.CancelFunc
}

// NewBot creates a new Telegram bot instance
func NewBot(cfg *config.Config, log *logger.Logger) (*Bot, error) {
	// Create bot API
	api, err := tgbotapi.NewBotAPI(cfg.Telegram.Token)
	if err != nil {
		return nil, fmt.Errorf("failed to create bot API: %w", err)
	}

	// Parse chief user ID
	chiefID, err := strconv.ParseInt(cfg.Telegram.UserID, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid chief user ID: %w", err)
	}

	// Create context
	ctx, cancel := context.WithCancel(context.Background())

	// Create handler
	handler := NewHandler(api, chiefID, cfg, log)

	bot := &Bot{
		api:     api,
		chiefID: chiefID,
		handler: handler,
		cfg:     cfg,
		log:     log,
		ctx:     ctx,
		cancel:  cancel,
	}

	return bot, nil
}

// Start starts the Telegram bot
func (b *Bot) Start() error {
	b.log.Info(b.cfg.Messages.Telegram.Logs.BotStarted, nil)

	// Configure update receiver
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := b.api.GetUpdatesChan(u)

	// Process updates
	for {
		select {
		case <-b.ctx.Done():
			return nil
		case update := <-updates:
			go b.handler.HandleUpdate(b.ctx, update)
		}
	}
}

// Stop gracefully stops the Telegram bot
func (b *Bot) Stop(ctx context.Context) error {
	b.log.Info("Stopping Telegram bot", nil)

	// Cancel context
	b.cancel()

	// Stop receiving updates
	b.api.StopReceivingUpdates()

	return nil
}

// SendOrderNotification sends order notification to chief (implements TelegramNotifier)
func (b *Bot) SendOrderNotification(ctx context.Context, order *domain.Order) error {
	message := fmt.Sprintf(
		"🛒 *Новый заказ #%s*\n\n"+
			"👤 User ID: `%d`\n"+
			"📦 Товар: %s\n"+
			"💰 Цена: %s\n"+
			"💵 Предоплата: %d%s\n"+
			"✅ Статус: %s\n\n"+
			"_Время заказа: %s_",
		order.ID,
		order.UserID,
		order.Item.Title,
		order.Item.Price,
		order.TotalAmount,
		order.Currency,
		order.Status,
		order.CreatedAt.Format("02.01.2006 15:04:05"),
	)

	msg := tgbotapi.NewMessage(b.chiefID, message)
	msg.ParseMode = "Markdown"

	_, err := b.api.Send(msg)
	if err != nil {
		return fmt.Errorf("failed to send notification: %w", err)
	}

	b.log.Info("Order notification sent to chief", map[string]interface{}{
		"order_id": order.ID,
		"chief_id": b.chiefID,
	})

	return nil
}
