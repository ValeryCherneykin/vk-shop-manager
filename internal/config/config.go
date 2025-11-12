package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

// Config holds the entire application configuration
type Config struct {
	App         AppConfig         `yaml:"app"`
	Logging     LoggingConfig     `yaml:"logging"`
	Shop        ShopConfig        `yaml:"shop"`
	Messages    MessagesConfig    `yaml:"messages"`
	States      StatesConfig      `yaml:"states"`
	Shutdown    ShutdownConfig    `yaml:"shutdown"`
	Performance PerformanceConfig `yaml:"performance"`

	// Environment-specific configs (not in YAML)
	Telegram TelegramConfig
	VK       VKConfig
}

// AppConfig defines application-level configuration
type AppConfig struct {
	Name        string `yaml:"name"`
	Version     string `yaml:"version"`
	Environment string `yaml:"environment"`
}

// LoggingConfig defines logging configuration
type LoggingConfig struct {
	Level    string `yaml:"level"`
	Format   string `yaml:"format"`
	Output   string `yaml:"output"`
	FilePath string `yaml:"file_path"`
}

// ShopConfig defines shop-specific configuration
type ShopConfig struct {
	Name               string `yaml:"name"`
	MarketURL          string `yaml:"market_url"`
	RulesURL           string `yaml:"rules_url"`
	PrepaymentAmount   int    `yaml:"prepayment_amount"`
	PrepaymentCurrency string `yaml:"prepayment_currency"`
	QRCodeAttachment   string `yaml:"qr_code_attachment"`
}

// MessagesConfig holds all bot messages
type MessagesConfig struct {
	VK       VKMessages       `yaml:"vk"`
	Telegram TelegramMessages `yaml:"telegram"`
}

// VKMessages defines VK bot messages
type VKMessages struct {
	Greeting          GreetingMessage          `yaml:"greeting"`
	Unknown           SimpleMessage            `yaml:"unknown"`
	Menu              MenuMessages             `yaml:"menu"`
	Item              ItemMessages             `yaml:"item"`
	Agreement         AgreementMessages        `yaml:"agreement"`
	Prepayment        PrepaymentMessages       `yaml:"prepayment"`
	Payment           PaymentMessages          `yaml:"payment"`
	Logs              LogMessages              `yaml:"logs"`
}

// TelegramMessages defines Telegram bot messages
type TelegramMessages struct {
	Greeting GreetingMessage       `yaml:"greeting"`
	Menu     TelegramMenuMessages  `yaml:"menu"`
	Logs     TelegramLogMessages   `yaml:"logs"`
}

// GreetingMessage defines greeting configuration
type GreetingMessage struct {
	Text     string   `yaml:"text"`
	Triggers []string `yaml:"triggers"`
}

// SimpleMessage defines a simple text message
type SimpleMessage struct {
	Text string `yaml:"text"`
}

// MenuMessages defines menu-related messages
type MenuMessages struct {
	OrderFromShop OrderMessage `yaml:"order_from_shop"`
	OrderCustom   OrderMessage `yaml:"order_custom"`
}

// OrderMessage defines order button and response
type OrderMessage struct {
	Button   string `yaml:"button"`
	Response string `yaml:"response"`
}

// ItemMessages defines item-related messages
type ItemMessages struct {
	SelectedTemplate string `yaml:"selected_template"`
	GoodChoice       string `yaml:"good_choice"`
	InterestedText   string `yaml:"interested_text"`
}

// AgreementMessages defines agreement-related messages
type AgreementMessages struct {
	Button    string `yaml:"button"`
	RulesText string `yaml:"rules_text"`
}

// PrepaymentMessages defines prepayment-related messages
type PrepaymentMessages struct {
	Instructions       string `yaml:"instructions"`
	QRCaption          string `yaml:"qr_caption"`
	ConfirmationPrompt string `yaml:"confirmation_prompt"`
	ButtonPaid         string `yaml:"button_paid"`
}

// PaymentMessages defines payment-related messages
type PaymentMessages struct {
	ThankYou     string `yaml:"thank_you"`
	Confirmation string `yaml:"confirmation"`
}

// LogMessages defines log message templates
type LogMessages struct {
	ReceivedMessage          string `yaml:"received_message"`
	UserSelectedItem         string `yaml:"user_selected_item"`
	SendError                string `yaml:"send_error"`
	SendGreetingError        string `yaml:"send_greeting_error"`
	SendInstructionsError    string `yaml:"send_instructions_error"`
	SendCustomModelError     string `yaml:"send_custom_model_error"`
	SendPrepaymentError      string `yaml:"send_prepayment_error"`
	SendQRError              string `yaml:"send_qr_error"`
	SendPaymentButtonError   string `yaml:"send_payment_button_error"`
	SendThankYouError        string `yaml:"send_thank_you_error"`
	SendConfirmationError    string `yaml:"send_confirmation_error"`
	BotStarted               string `yaml:"bot_started"`
	UnauthorizedUser         string `yaml:"unauthorized_user"`
}

// TelegramMenuMessages defines Telegram menu messages
type TelegramMenuMessages struct {
	VKButton     string `yaml:"vk_button"`
	TwitchButton string `yaml:"twitch_button"`
}

// TelegramLogMessages defines Telegram log messages
type TelegramLogMessages struct {
	UnauthorizedUser         string `yaml:"unauthorized_user"`
	ErrorSendingMenu         string `yaml:"error_sending_menu"`
	ErrorConfirmingCallback  string `yaml:"error_confirming_callback"`
	BotStarted               string `yaml:"bot_started"`
}

// StatesConfig defines state constants
type StatesConfig struct {
	WaitingForGreet               string `yaml:"waiting_for_greet"`
	Greeted                       string `yaml:"greeted"`
	WaitingForItemSelection       string `yaml:"waiting_for_item_selection"`
	WaitingForAgreement           string `yaml:"waiting_for_agreement"`
	WaitingForPrepayment          string `yaml:"waiting_for_prepayment"`
	WaitingForPaymentConfirmation string `yaml:"waiting_for_payment_confirmation"`
}

// ShutdownConfig defines graceful shutdown configuration
type ShutdownConfig struct {
	TimeoutSeconds int      `yaml:"timeout_seconds"`
	Signals        []string `yaml:"signals"`
}

// PerformanceConfig defines performance-related configuration
type PerformanceConfig struct {
	WorkerPoolSize        int `yaml:"worker_pool_size"`
	MessageBufferSize     int `yaml:"message_buffer_size"`
	MaxConcurrentHandlers int `yaml:"max_concurrent_handlers"`
}

// TelegramConfig holds Telegram bot configuration from environment
type TelegramConfig struct {
	Token  string
	BotID  string
	UserID string
}

// VKConfig holds VK bot configuration from environment
type VKConfig struct {
	Token   string
	GroupID string
}

// Load loads configuration from YAML file and environment variables
func Load(configPath string) (*Config, error) {
	// Load environment variables
	if err := loadEnv(); err != nil {
		return nil, fmt.Errorf("failed to load env: %w", err)
	}

	// Set default config path
	if configPath == "" {
		configPath = "config.yml"
	}

	// Read YAML file
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Parse YAML
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Load environment-specific configs
	cfg.Telegram = loadTelegramConfig()
	cfg.VK = loadVKConfig()

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &cfg, nil
}

// loadEnv loads environment variables from .env file
func loadEnv() error {
	// Skip if running in Docker
	if os.Getenv("IN_DOCKER") == "true" {
		return nil
	}

	// Load .env file (ignore if not exists)
	_ = godotenv.Load()

	return nil
}

// loadTelegramConfig loads Telegram configuration from environment
func loadTelegramConfig() TelegramConfig {
	return TelegramConfig{
		Token:  os.Getenv("TELEGRAM_BOT_TOKEN"),
		BotID:  os.Getenv("TELEGRAM_BOT_ID"),
		UserID: os.Getenv("TELEGRAM_CHIEF_USER_ID"),
	}
}

// loadVKConfig loads VK configuration from environment
func loadVKConfig() VKConfig {
	return VKConfig{
		Token:   os.Getenv("VK_TOKEN"),
		GroupID: os.Getenv("VK_GROUP_ID"),
	}
}

// Validate validates the configuration
func (c *Config) Validate() error {
	// Validate Telegram config
	if c.Telegram.Token == "" {
		return fmt.Errorf("TELEGRAM_BOT_TOKEN is required")
	}
	if c.Telegram.UserID == "" {
		return fmt.Errorf("TELEGRAM_CHIEF_USER_ID is required")
	}

	// Validate VK config
	if c.VK.Token == "" {
		return fmt.Errorf("VK_TOKEN is required")
	}
	if c.VK.GroupID == "" {
		return fmt.Errorf("VK_GROUP_ID is required")
	}

	return nil
}
