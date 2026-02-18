# 🚀 Quick Start Guide - Bolina Chat

## Prerequisites

1. **Install Docker** (for PostgreSQL database):
   ```bash
   # Ubuntu/Debian
   curl -fsSL https://get.docker.com | sh

   # macOS
   brew install --cask docker
   ```

2. **Go 1.22+** is already installed

## Option 1: Quick Start (Recommended)

```bash
# Start everything with one command
make dev
```

This will:
- Start PostgreSQL in Docker
- Build the application
- Start the server on http://localhost:8080

## Option 2: Step-by-Step

```bash
# 1. Start PostgreSQL
make docker-up

# 2. Build the app
make build

# 3. Run the app
./bolina-chat
```

## Option 3: With LLM Integration

For better (and funnier) responses, set up an API key:

```bash
# Using OpenAI
export OPENAI_API_KEY="sk-your-key-here"

# OR using OpenRouter (recommended - access to multiple models)
export OPENROUTER_API_KEY="your-key-here"

# Then start
make dev
```

## Configuration

### Get Free API Keys:

1. **OpenRouter** (Recommended):
   - Visit https://openrouter.ai/
   - Sign up and get 200K free tokens/month
   - Supports multiple models

2. **OpenAI**:
   - Visit https://platform.openai.com/
   - Get API key from your account

3. **PicoClaw** (from your docs):
   ```bash
   export LLM_BASE_URL="http://your-picoclaw:port/v1"
   export OPENAI_API_KEY="your-picoclaw-key"
   ```

## Usage

1. Open http://localhost:8080
2. Create account with your name and email
3. Save your UUID token (for future logins)
4. Click "New Chat"
5. Ask anything and get hilariously wrong answers!

## Stopping the Application

```bash
# Stop everything
make stop

# Or just stop the database
make docker-down
```

## Troubleshooting

### Docker not found?
```bash
# Install Docker first
curl -fsSL https://get.docker.com | sh

# Start Docker daemon
sudo systemctl start docker
```

### Port 8080 already in use?
```bash
# Use a different port
PORT=3000 ./bolina-chat
```

### Database connection error?
```bash
# Make sure PostgreSQL is running
docker ps

# Restart PostgreSQL
make docker-down
make docker-up
```

## Directory Structure

```
bolina-chat/
├── bolina-chat          # The compiled binary
├── cmd/server/          # Main application code
├── internal/            # Internal packages
│   ├── database/        # Database logic
│   ├── handlers/        # HTTP handlers
│   ├── llm/            # LLM integration
│   └── models/         # Data models
├── static/             # Static files (CSS, JS, images)
├── templates/          # HTML templates
├── Makefile            # Build commands
├── docker-compose.yml  # Docker setup
└── README.md          # Full documentation
```

## Next Steps

- Read the full [README.md](README.md) for detailed documentation
- Customize the color scheme in templates
- Add your own "stupid response" patterns in `internal/llm/llm.go`
- Deploy to production (see README for deployment options)

## Need Help?

Check the main [README.md](README.md) or run:
```bash
make help
```

---

Happy chatting with the worst AI ever! 🎀
