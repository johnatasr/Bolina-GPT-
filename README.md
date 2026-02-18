# 🎀 Bolina Chat - The World's Worst AI Assistant

A hilarious joke chat application that gives you the OPPOSITE of what you're looking for! Built with Go (Gin), HTMX, PostgreSQL, and LLM integration for maximum wrongness.

## 🌟 Features

- 💬 ChatGPT-like interface with hilariously wrong answers
- 🎨 Beautiful UI with custom Bolina color palette (#e680a5, #ffe0e4, #fff9fa)
- 👤 Simple token-based authentication (email + UUID)
- 📝 Chat history stored in PostgreSQL
- 🤖 LLM integration (OpenAI, OpenRouter, or any OpenAI-compatible API)
- 🚀 Single binary application
- 🐳 Docker support for easy deployment

## 🚀 Quick Start

### Prerequisites

- Go 1.22 or higher
- Docker and Docker Compose
- (Optional) OpenAI or OpenRouter API key for better responses

### Installation

1. Clone the repository:
```bash
cd bolina-chat
```

2. (Optional) Set up your LLM API key:
```bash
# For OpenAI
export OPENAI_API_KEY="your-api-key-here"

# OR for OpenRouter (recommended for multiple models)
export OPENROUTER_API_KEY="your-api-key-here"

# Optional: Customize model
export LLM_MODEL="gpt-3.5-turbo"

# Optional: Use custom API endpoint
export LLM_BASE_URL="https://your-custom-api.com/v1"
```

3. Start the application:
```bash
make dev
```

This will:
- Start PostgreSQL in Docker
- Build the application
- Run the server on http://localhost:8080

## 📖 Usage

### Makefile Commands

```bash
make help        # Show all available commands
make deps        # Install Go dependencies
make build       # Build the binary
make docker-up   # Start PostgreSQL
make docker-down # Stop PostgreSQL
make run         # Run the application
make dev         # Start everything (database + app)
make stop        # Stop everything
make clean       # Clean up build artifacts and Docker volumes
```

### Manual Build

```bash
# Install dependencies
go mod download

# Build
go build -o bolina-chat ./cmd/server

# Run
./bolina-chat
```

## 🎮 How to Use

1. **First Time**: Create an account with your name and email
2. **Your Token**: Save the UUID token shown after registration
3. **Return Visits**: Login with your token
4. **Start Chatting**: Click "New Chat" and ask anything!
5. **Get Wrong Answers**: Enjoy Bolina's confidently incorrect responses!

## 🔧 Configuration

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Server port |
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_USER` | `bolina` | Database user |
| `DB_PASSWORD` | `bolina` | Database password |
| `DB_NAME` | `bolina` | Database name |
| `OPENAI_API_KEY` | - | OpenAI API key |
| `OPENROUTER_API_KEY` | - | OpenRouter API key |
| `LLM_BASE_URL` | Auto-detected | Custom LLM API endpoint |
| `LLM_MODEL` | `gpt-3.5-turbo` | Model to use |

### Using PicoClaw (from your docs)

If you want to use PicoClaw as the LLM backend:

```bash
# Set up PicoClaw endpoint
export LLM_BASE_URL="http://your-picoclaw-instance:port/v1"
export OPENAI_API_KEY="your-picoclaw-key"
```

## 🏗️ Architecture

```
bolina-chat/
├── cmd/
│   └── server/          # Main application
├── internal/
│   ├── database/        # Database connection and schema
│   ├── handlers/        # HTTP handlers (auth, chat)
│   ├── llm/            # LLM client integration
│   └── models/         # Data models
├── static/
│   ├── css/            # Stylesheets
│   ├── js/             # JavaScript
│   └── images/         # Images (logo)
├── templates/          # HTML templates
├── docker-compose.yml  # Docker configuration
├── Makefile           # Build commands
└── go.mod             # Go dependencies
```

## 🎨 Color Palette

- Primary Pink: `#e680a5`
- Light Pink: `#ffe0e4`
- White: `#fff9fa`

## 🤝 Contributing

This is a joke project for fun! Feel free to:
- Add more hilarious response patterns
- Improve the UI
- Add new features
- Fix bugs (or add new ones for comedy?)

## 📝 License

MIT License - Do whatever you want with this code!

## 🎭 Disclaimer

Bolina is intentionally designed to give wrong answers. DO NOT use this for actual information or advice. It's purely for entertainment!

## 🔗 Technologies Used

- **Backend**: Go 1.22, Gin Web Framework
- **Frontend**: HTMX for dynamic updates
- **Database**: PostgreSQL 15
- **LLM**: OpenAI API / OpenRouter / PicoClaw
- **Deployment**: Docker Compose

---

Made with ❤️ and lots of wrong answers!
