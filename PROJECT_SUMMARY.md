# 🎀 Bolina Chat - Project Summary

## ✅ What's Been Built

A complete ChatGPT-like application that gives hilariously wrong answers!

### Core Features Implemented:

1. **Authentication System**
   - User registration with name and email
   - UUID token-based authentication
   - Persistent sessions with cookies
   - Simple login/logout flow

2. **Chat Interface**
   - ChatGPT-style UI with message bubbles
   - Real-time message updates
   - Chat history sidebar
   - Multiple chat sessions per user

3. **LLM Integration**
   - OpenAI API support
   - OpenRouter API support
   - Custom API endpoint support (for PicoClaw)
   - Fallback responses when API not configured
   - Special "stupid response" system prompt

4. **Database**
   - PostgreSQL schema with users, chat_sessions, and messages
   - Automatic schema initialization
   - Foreign key relationships
   - Indexed for performance

5. **UI/UX**
   - Custom Bolina color palette (#e680a5, #ffe0e4, #fff9fa)
   - HTMX for dynamic updates (no page reloads)
   - Responsive design
   - Smooth animations
   - Bolina logo integration

6. **Build System**
   - Single binary compilation
   - Makefile with helpful commands
   - Docker Compose for PostgreSQL
   - Easy deployment

## 📁 Project Structure

```
bolina-chat/
├── cmd/server/main.go           # Main application entry point
├── internal/
│   ├── database/database.go     # Database connection & schema
│   ├── handlers/
│   │   ├── auth.go             # Authentication handlers
│   │   └── chat.go             # Chat handlers
│   ├── llm/llm.go              # LLM client integration
│   └── models/user.go           # Data models
├── templates/                   # HTML templates
│   ├── base.html               # Base template with styles
│   ├── login.html              # Login/registration page
│   ├── chat.html               # Main chat page
│   ├── chat-welcome.html       # Welcome screen
│   ├── chat-messages.html      # Chat messages view
│   └── message.html            # Single message component
├── static/
│   └── images/
│       └── bolina-logo.jpeg    # Bolina logo
├── Makefile                     # Build commands
├── docker-compose.yml           # PostgreSQL setup
├── go.mod                       # Go dependencies
├── README.md                    # Full documentation
├── QUICKSTART.md               # Quick start guide
└── CONTRIBUTING.md             # Contribution guide

## 🚀 How to Run

### Quick Start:
```bash
make dev
```

### With LLM API:
```bash
export OPENAI_API_KEY="your-key"
# or
export OPENROUTER_API_KEY="your-key"

make dev
```

Visit: http://localhost:8080

## 🎯 How It Works

1. **User Flow**:
   - User visits landing page
   - Creates account or logs in with token
   - Creates new chat session
   - Sends messages
   - Receives hilariously wrong answers

2. **Technical Flow**:
   - Gin handles HTTP routing
   - HTMX makes async requests
   - PostgreSQL stores everything
   - LLM generates responses (or fallback used)
   - Messages streamed back to UI

3. **LLM System**:
   - Special system prompt instructs LLM to be wrong
   - API calls to OpenAI/OpenRouter compatible endpoints
   - Fallback funny responses if API not configured
   - Async response generation

## 🔧 Environment Variables

- `PORT` - Server port (default: 8080)
- `DB_HOST` - PostgreSQL host (default: localhost)
- `DB_PORT` - PostgreSQL port (default: 5432)
- `DB_USER` - Database user (default: bolina)
- `DB_PASSWORD` - Database password (default: bolina)
- `DB_NAME` - Database name (default: bolina)
- `OPENAI_API_KEY` - OpenAI API key
- `OPENROUTER_API_KEY` - OpenRouter API key
- `LLM_BASE_URL` - Custom LLM endpoint
- `LLM_MODEL` - Model to use (default: gpt-3.5-turbo)

## 🎨 Design System

**Colors:**
- Primary Pink: #e680a5
- Light Pink: #ffe0e4
- White: #fff9fa

**Typography:**
- System fonts for performance
- Bold headings
- Clean, readable body text

**Components:**
- Rounded corners (8-12px)
- Soft shadows
- Smooth transitions
- Pink accent colors

## 📊 Database Schema

**users:**
- id (UUID)
- name
- email (unique)
- token (unique, for auth)
- created_at

**chat_sessions:**
- id (UUID)
- user_id (FK -> users)
- title
- created_at
- updated_at

**messages:**
- id (UUID)
- chat_session_id (FK -> chat_sessions)
- role (user/assistant)
- content
- created_at

## 🎭 The "Stupid Response" System

Located in `internal/llm/llm.go`:

1. **System Prompt**: Instructs LLM to give opposite/wrong answers
2. **Fallback Responses**: 8 pre-written funny responses
3. **Response Selection**: Based on message length for variety

Example prompt:
> "You are Bolina, the world's WORST AI assistant. Your job is to give 
> hilariously wrong, opposite, and completely unhelpful answers..."

## 🧪 Testing

Currently manual testing. To test:

```bash
make dev
# Open http://localhost:8080
# Create account
# Start chat
# Verify responses are funny and wrong!
```

## 📦 Dependencies

- github.com/gin-gonic/gin - Web framework
- github.com/google/uuid - UUID generation
- github.com/lib/pq - PostgreSQL driver
- HTMX (CDN) - Dynamic UI updates

## 🚢 Deployment Options

1. **Single Binary**: Just copy `bolina-chat` and run
2. **Docker**: Add Dockerfile for containerization
3. **Cloud**: Deploy to any VPS/cloud platform
4. **PaaS**: Heroku, Railway, Fly.io compatible

## ✨ Future Ideas

- WebSocket for real-time updates
- Image generation (intentionally wrong)
- Voice input/output
- Share chat sessions
- Export chat history
- Multiple Bolina personalities
- Markdown support
- Dark mode

## 🎉 Ready to Use!

The application is complete and ready to run. Just need Docker for PostgreSQL,
and optionally an LLM API key for better responses.

Everything works as specified:
- ✅ Go + Gin backend
- ✅ HTMX frontend
- ✅ PostgreSQL database
- ✅ Token-based auth
- ✅ Chat history
- ✅ LLM integration
- ✅ Bolina branding
- ✅ Single binary build
- ✅ Docker setup
- ✅ Makefile

Have fun with the worst AI assistant ever! 🎀
