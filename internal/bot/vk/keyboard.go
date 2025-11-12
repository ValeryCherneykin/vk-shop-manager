package vk

import (
	"github.com/SevereCloud/vksdk/v3/object"

	"github.com/ValeryCherneykin/vk-shop-manager/internal/config"
)

// KeyboardFactory creates VK keyboards (Factory pattern)
type KeyboardFactory struct {
	cfg *config.Config
}

// NewKeyboardFactory creates a new KeyboardFactory
func NewKeyboardFactory(cfg *config.Config) *KeyboardFactory {
	return &KeyboardFactory{
		cfg: cfg,
	}
}

// CreateMainMenuKeyboard creates the main menu keyboard
func (f *KeyboardFactory) CreateMainMenuKeyboard() object.MessagesKeyboard {
	return object.MessagesKeyboard{
		OneTime: false,
		Buttons: [][]object.MessagesKeyboardButton{
			{
				{
					Action: object.MessagesKeyboardButtonAction{
						Type:    "text",
						Label:   f.cfg.Messages.VK.Menu.OrderFromShop.Button,
						Payload: `{"command": "order_model"}`,
					},
					Color: "primary",
				},
				{
					Action: object.MessagesKeyboardButtonAction{
						Type:    "text",
						Label:   f.cfg.Messages.VK.Menu.OrderCustom.Button,
						Payload: `{"command": "order_custom_model"}`,
					},
					Color: "primary",
				},
			},
		},
	}
}

// CreateMarketKeyboard creates the market keyboard
func (f *KeyboardFactory) CreateMarketKeyboard() object.MessagesKeyboard {
	return object.MessagesKeyboard{
		OneTime: false,
		Buttons: [][]object.MessagesKeyboardButton{
			{
				{
					Action: object.MessagesKeyboardButtonAction{
						Type:  "open_link",
						Label: "Перейти к товарам 🛒",
						Link:  f.cfg.Shop.MarketURL,
					},
				},
			},
		},
	}
}

// CreateAgreementKeyboard creates the agreement keyboard
func (f *KeyboardFactory) CreateAgreementKeyboard() object.MessagesKeyboard {
	return object.MessagesKeyboard{
		OneTime: true,
		Buttons: [][]object.MessagesKeyboardButton{
			{
				{
					Action: object.MessagesKeyboardButtonAction{
						Type:    "text",
						Label:   f.cfg.Messages.VK.Agreement.Button,
						Payload: `{"command": "agree"}`,
					},
					Color: "positive",
				},
			},
		},
	}
}

// CreatePaymentConfirmationKeyboard creates the payment confirmation keyboard
func (f *KeyboardFactory) CreatePaymentConfirmationKeyboard() object.MessagesKeyboard {
	return object.MessagesKeyboard{
		OneTime: true,
		Buttons: [][]object.MessagesKeyboardButton{
			{
				{
					Action: object.MessagesKeyboardButtonAction{
						Type:  "text",
						Label: f.cfg.Messages.VK.Prepayment.ButtonPaid,
					},
					Color: "primary",
				},
			},
		},
	}
}
