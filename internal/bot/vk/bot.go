package vk

import (
	"context"
	"fmt"
	"strconv"

	"github.com/SevereCloud/vksdk/v3/api"
	"github.com/SevereCloud/vksdk/v3/events"
	"github.com/SevereCloud/vksdk/v3/longpoll-bot"

	"github.com/ValeryCherneykin/vk-shop-manager/internal/config"
	"github.com/ValeryCherneykin/vk-shop-manager/internal/logger"
	"github.com/ValeryCherneykin/vk-shop-manager/internal/service"
)

// Bot represents the VK bot
type Bot struct {
	api         *api.VK
	longPoll    *longpoll.LongPoll
	handler     *Handler
	cfg         *config.Config
	log         *logger.Logger
	ctx         context.Context
	cancel      context.CancelFunc
}

// NewBot creates a new VK bot instance
func NewBot(
	cfg *config.Config,
	orderService *service.OrderService,
	log *logger.Logger,
) (*Bot, error) {
	// Create VK API client
	vkAPI := api.NewVK(cfg.VK.Token)

	// Parse group ID
	groupID, err := strconv.Atoi(cfg.VK.GroupID)
	if err != nil {
		return nil, fmt.Errorf("invalid group ID: %w", err)
	}

	// Create long poll client
	lp, err := longpoll.NewLongPoll(vkAPI, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to create long poll: %w", err)
	}

	// Create context
	ctx, cancel := context.WithCancel(context.Background())

	// Create message sender
	sender := NewSender(vkAPI, cfg, log)

	// Create keyboard factory
	keyboardFactory := NewKeyboardFactory(cfg)

	// Create message factory
	messageFactory := NewMessageFactory(cfg)

	// Create handler
	handler := NewHandler(orderService, sender, keyboardFactory, messageFactory, cfg, log)

	bot := &Bot{
		api:      vkAPI,
		longPoll: lp,
		handler:  handler,
		cfg:      cfg,
		log:      log,
		ctx:      ctx,
		cancel:   cancel,
	}

	// Register event handlers
	bot.registerHandlers()

	return bot, nil
}

// registerHandlers registers event handlers for the bot
func (b *Bot) registerHandlers() {
	b.longPoll.MessageNew(func(ctx context.Context, obj events.MessageNewObject) {
		// Handle message in a goroutine to not block long poll
		go b.handler.HandleMessage(b.ctx, obj)
	})
}

// Start starts the VK bot
func (b *Bot) Start() error {
	b.log.Info(b.cfg.Messages.VK.Logs.BotStarted, nil)

	// Run long poll (blocking call)
	if err := b.longPoll.Run(); err != nil {
		return fmt.Errorf("long poll error: %w", err)
	}

	return nil
}

// Stop gracefully stops the VK bot
func (b *Bot) Stop(ctx context.Context) error {
	b.log.Info("Stopping VK bot", nil)

	// Cancel context to stop all handlers
	b.cancel()

	// Shutdown long poll
	b.longPoll.Shutdown()

	return nil
}
