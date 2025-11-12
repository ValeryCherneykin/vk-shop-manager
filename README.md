# 🛍️ VK Shop Manager

<div align="center">

[![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?style=for-the-badge&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/license-MIT-blue.svg?style=for-the-badge)](LICENSE)
[![Code Quality](https://img.shields.io/badge/code%20quality-A+-brightgreen?style=for-the-badge)](https://github.com/golangci/golangci-lint)
[![Architecture](https://img.shields.io/badge/architecture-clean-orange?style=for-the-badge)](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg?style=for-the-badge)](CONTRIBUTING.md)

**Production-grade VK marketplace automation with real-time Telegram notifications**

*Built with Clean Architecture • Dependency Injection • Graceful Shutdown • Type Safety*

[Features](#-features) • [Quick Start](#-getting-started) • [Architecture](#-architecture) • [Documentation](#-tech-stack)

---

</div>

## 🎯 Overview

**VK Shop Manager** is an enterprise-grade bot system engineered for managing VK marketplace operations with seamless Telegram integration. Architected with SOLID principles, comprehensive error handling, and production-ready patterns.

## ✨ Features

### 🏗️ Architecture & Design
- **Clean Architecture** - Domain-driven design with clear separation of concerns
- **SOLID Principles** - Single responsibility, dependency inversion, interface segregation
- **Design Patterns** - Factory, Strategy, Repository, Observer, Dependency Injection
- **Concurrent-Safe** - Thread-safe session management with RWMutex
- **Context Propagation** - Proper context handling for cancellation and timeouts

### 🤖 Bot Capabilities
- **Dual Bot System** - VK bot for customers + Telegram bot for admin notifications
- **State Machine** - FSM-based conversation flow with 6 distinct states
- **Smart Messaging** - Template-based message factory with variable substitution
- **Dynamic Keyboards** - Factory pattern for flexible keyboard generation
- **Order Management** - Complete order lifecycle from selection to payment

### 🔧 Production Features
- **Graceful Shutdown** - Signal handling with configurable timeout (default: 10s)
- **Structured Logging** - Zerolog with JSON/console formats, multiple log levels
- **Hot Reload Ready** - YAML configuration without recompilation
- **Error Handling** - Comprehensive error wrapping and logging
- **Health Checks** - Ready for Kubernetes/Docker health probes

### 🛡️ Security & Quality
- **Environment Variables** - Secrets managed via .env (never committed)
- **Input Validation** - Config validation on startup
- **20+ Linters** - golangci-lint with strict rules (gosec, gocritic, revive)
- **No Hardcoded Data** - All URLs, tokens, and messages in config files
- **Type Safety** - Strict Go typing with interface-based design

### 🐳 DevOps & Deployment
- **Docker Ready** - Multi-stage Dockerfile + docker-compose
- **Makefile** - 15+ commands for dev workflow (build, test, lint, docker-*)
- **CI/CD Ready** - Prepared for GitHub Actions, GitLab CI
- **Monitoring Ready** - Structured logs for ELK/Loki integration
- **Scalable** - Configurable worker pools and buffer sizes

## 📋 Table of Contents

- [Architecture](#-architecture)
- [Project Structure](#-project-structure)
- [Tech Stack](#-tech-stack)
- [Getting Started](#-getting-started)
- [Configuration](#-configuration)
- [Development](#-development)
- [Deployment](#-deployment)
- [Design Patterns](#-design-patterns)
- [Contributing](#-contributing)

## 🏗 Architecture

The application follows **Clean Architecture** principles with clear separation of concerns:

```
┌─────────────────────────────────────────────────────────────┐
│                    Presentation Layer                        │
│          ┌──────────────┐      ┌──────────────┐            │
│          │   VK Bot     │      │ Telegram Bot │            │
│          │  (Handler)   │      │  (Handler)   │            │
│          └──────┬───────┘      └──────┬───────┘            │
└─────────────────┼──────────────────────┼───────────────────┘
                  │                      │
┌─────────────────┼──────────────────────┼───────────────────┐
│                 │   Service Layer      │                    │
│          ┌──────▼───────┐      ┌──────▼───────┐           │
│          │OrderService  │◄────►│Notification  │           │
│          │              │      │   Service    │           │
│          └──────┬───────┘      └──────────────┘           │
└─────────────────┼──────────────────────────────────────────┘
                  │
┌─────────────────┼──────────────────────────────────────────┐
│                 │  Repository Layer                         │
│          ┌──────▼───────┐                                   │
│          │   Session    │  ← Thread-safe with RWMutex     │
│          │  Repository  │                                   │
│          └──────┬───────┘                                   │
└─────────────────┼──────────────────────────────────────────┘
                  │
┌─────────────────▼──────────────────────────────────────────┐
│                    Domain Layer                             │
│   ┌─────────┐    ┌─────────┐    ┌─────────┐              │
│   │  Order  │    │ Session │    │  State  │              │
│   │ Entity  │    │ Entity  │    │  Enum   │              │
│   └─────────┘    └─────────┘    └─────────┘              │
└─────────────────────────────────────────────────────────────┘
```

### 🎨 Design Patterns Applied

| Pattern | Location | Purpose |
|---------|----------|---------|
| **Factory** | `KeyboardFactory`, `MessageFactory` | Centralized creation of keyboards and messages |
| **Strategy** | `Handler` states | Different handling strategies per conversation state |
| **Repository** | `SessionRepository` | Abstract data access with interface |
| **Observer** | `NotificationService` | Notify multiple channels on events |
| **Dependency Injection** | All constructors | Loose coupling, high testability |
| **Singleton** | `Logger`, `Config` | Single instance of infrastructure |

### 🔑 Key Architectural Decisions

- **No ORM** - Direct API usage for better performance
- **In-Memory State** - Fast session management (can swap to Redis)
- **Context Everywhere** - Proper cancellation and timeout handling
- **Interface-First** - All dependencies defined as interfaces
- **Error Wrapping** - Using `fmt.Errorf` with `%w` for error chains

## 📁 Project Structure

```
.
├── cmd/
│   └── main.go                 # Application entry point
├── internal/
│   ├── app/                    # Application lifecycle management
│   │   └── app.go              # App initialization & graceful shutdown
│   ├── bot/
│   │   ├── vk/                 # VK bot implementation
│   │   │   ├── bot.go          # Bot core
│   │   │   ├── handler.go      # Message handler (Strategy pattern)
│   │   │   ├── keyboard.go     # Keyboard factory
│   │   │   ├── message.go      # Message factory
│   │   │   └── sender.go       # VK API sender
│   │   └── telegram/           # Telegram bot implementation
│   │       ├── bot.go          # Bot core + notifications
│   │       └── handler.go      # Update handler
│   ├── config/                 # Configuration management
│   │   └── config.go           # YAML + env config loader
│   ├── domain/                 # Domain entities
│   │   ├── order.go            # Order entity
│   │   ├── session.go          # Session entity
│   │   └── state.go            # State enum
│   ├── logger/                 # Structured logging
│   │   └── logger.go           # Zerolog wrapper
│   ├── repository/             # Data access layer
│   │   └── session_repository.go  # Thread-safe session storage
│   └── service/                # Business logic layer
│       ├── order_service.go    # Order processing logic
│       └── notification_service.go # Notification logic
├── config.yml                  # Main configuration file
├── .env.example                # Environment variables template
├── docker-compose.yml          # Docker composition
├── Dockerfile                  # Container image
├── Makefile                    # Development tasks
├── .golangci.yml               # Linter configuration
├── go.mod                      # Go module definition
└── README.md                   # This file
```

## 🛠 Tech Stack

- **Language**: Go 1.23+
- **VK API**: [SevereCloud/vksdk](https://github.com/SevereCloud/vksdk) v3
- **Telegram API**: [go-telegram-bot-api](https://github.com/go-telegram-bot-api/telegram-bot-api) v5
- **Logging**: [zerolog](https://github.com/rs/zerolog) - High-performance structured logging
- **Config**: [yaml.v3](https://gopkg.in/yaml.v3) + [godotenv](https://github.com/joho/godotenv)
- **Code Quality**: golangci-lint with 20+ linters enabled

## 🚀 Getting Started

### Prerequisites

- Go 1.23 or higher
- VK community with access token
- Telegram bot token from [@BotFather](https://t.me/BotFather)
- Make (optional, for convenience)

### Installation

1. **Clone the repository**
   ```bash
   git clone https://github.com/yourusername/chiefBot.git
   cd chiefBot
   ```

2. **Install dependencies**
   ```bash
   go mod download
   # or
   make deps
   ```

3. **Setup configuration**
   ```bash
   # Copy environment template
   cp .env.example .env

   # Edit .env with your credentials
   nano .env
   ```

4. **Configure shop settings**

   Edit `config.yml` to customize:
   - Shop name and URLs
   - Bot messages (Russian/English)
   - Payment settings
   - Logging preferences

5. **Run the application**
   ```bash
   # Direct run
   go run cmd/main.go

   # Or using Makefile
   make run
   ```

## ⚙️ Configuration

### Environment Variables (`.env`)

```env
# VK Bot Configuration
VK_TOKEN=your_vk_group_access_token
VK_GROUP_ID=your_vk_group_id

# Telegram Bot Configuration
TELEGRAM_BOT_TOKEN=your_telegram_bot_token
TELEGRAM_BOT_ID=your_bot_id
TELEGRAM_CHIEF_USER_ID=admin_telegram_user_id

# Application Environment
APP_ENV=production
IN_DOCKER=false
```

### Application Configuration (`config.yml`)

The main configuration file controls:
- **App Settings**: Name, version, environment
- **Logging**: Level, format, output destination
- **Shop Config**: URLs, payment details, QR codes
- **Messages**: All bot texts (supports templating)
- **States**: Conversation flow states
- **Shutdown**: Graceful shutdown timeouts
- **Performance**: Worker pools, buffer sizes

Example:
```yaml
app:
  name: "vk-shop-manager"
  version: "2.0.0"
  environment: "production"

logging:
  level: "info"
  format: "json"
  output: "stdout"

shop:
  name: "Your Shop Name"
  prepayment_amount: 1000
  # ... more settings
```

## 🔨 Development

### Available Make Commands

```bash
make help          # Show all available commands
make run           # Run the application
make build         # Build binary
make test          # Run tests with coverage
make lint          # Run linter
make lint-fix      # Run linter with auto-fix
make fmt           # Format code
make clean         # Remove build artifacts
make deps          # Download dependencies
make tidy          # Tidy dependencies
make check         # Run all checks (fmt, lint, test)
```

### Code Quality

The project enforces high code quality standards:

- **20+ Linters**: Including gosec, gocritic, revive, staticcheck
- **Strict Rules**:
  - No `fmt.Print*` for logging
  - No `time.Sleep` in production code
  - No `http.DefaultClient`
  - Mandatory error checking
- **Cyclomatic Complexity**: Max 20
- **100% Error Handling**: All errors must be checked

Run linter:
```bash
make lint
```

## 🐳 Deployment

### Using Docker

```bash
# Build image
make docker-build

# Start services
make docker-up

# View logs
make docker-logs

# Stop services
make docker-down
```

### Using Docker Compose

```bash
# Start
docker-compose up -d

# Stop
docker-compose down

# View logs
docker-compose logs -f
```

### Environment Setup

For production deployment:

1. Set `IN_DOCKER=true` in your environment
2. Configure volumes for persistent storage
3. Set appropriate resource limits
4. Enable health checks
5. Use secrets management for tokens

## 🎨 Design Patterns

### Factory Pattern
- **KeyboardFactory**: Creates VK keyboards based on state
- **MessageFactory**: Generates templated messages with substitutions

### Repository Pattern
- **SessionRepository**: Abstracts session storage with interface
- Thread-safe in-memory implementation with RWMutex

### Strategy Pattern
- **Handler**: Different strategies for each user state
- Decoupled state handling logic

### Dependency Injection
- Constructor injection for all dependencies
- Promotes testability and loose coupling

### Observer Pattern
- **NotificationService**: Observes order events
- Sends notifications to multiple channels

## 🧪 Testing

```bash
# Run all tests
make test

# Run with coverage report
make test-coverage

# Run specific package tests
go test ./internal/service/...
```

## 📝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Commit Guidelines

- Use conventional commits format
- Write meaningful commit messages
- Keep commits atomic and focused

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- [SevereCloud/vksdk](https://github.com/SevereCloud/vksdk) - Excellent VK SDK
- [go-telegram-bot-api](https://github.com/go-telegram-bot-api/telegram-bot-api) - Telegram Bot API
- [zerolog](https://github.com/rs/zerolog) - Fast structured logging

## 📧 Contact

For questions or suggestions, please open an issue on GitHub.

---

**Built with ❤️ and Clean Architecture principles**
