package handlers

import (
	"bolina-chat/internal/llm"
	"bolina-chat/internal/models"
	"database/sql"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ChatHandler struct {
	db        *sql.DB
	llmClient *llm.LLMClient
}

func NewChatHandler(db *sql.DB, llmClient *llm.LLMClient) *ChatHandler {
	return &ChatHandler{
		db:        db,
		llmClient: llmClient,
	}
}

func (h *ChatHandler) ShowChatPage(c *gin.Context) {
	user := c.MustGet("user").(models.User)

	sessions, err := h.getChatSessions(user.ID)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"Error": "Failed to load chat sessions",
		})
		return
	}

	c.HTML(http.StatusOK, "chat.html", gin.H{
		"User":          user,
		"ChatSessions":  sessions,
		"LLMConfigured": h.llmClient.IsConfigured(),
	})
}

func (h *ChatHandler) CreateSession(c *gin.Context) {
	user := c.MustGet("user").(models.User)

	sessionID := uuid.New()
	title := "New Chat"

	_, err := h.db.Exec(
		"INSERT INTO chat_sessions (id, user_id, title) VALUES ($1, $2, $3)",
		sessionID, user.ID, title,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create session"})
		return
	}

	c.Header("HX-Redirect", fmt.Sprintf("/chat?session=%s", sessionID))
	c.Status(http.StatusOK)
}

func (h *ChatHandler) GetSession(c *gin.Context) {
	user := c.MustGet("user").(models.User)
	sessionID := c.Query("session")

	if sessionID == "" {
		sessions, _ := h.getChatSessions(user.ID)
		c.HTML(http.StatusOK, "chat-welcome.html", gin.H{
			"User":         user,
			"ChatSessions": sessions,
		})
		return
	}

	var session models.ChatSession
	err := h.db.QueryRow(
		"SELECT id, user_id, title, created_at FROM chat_sessions WHERE id = $1 AND user_id = $2",
		sessionID, user.ID,
	).Scan(&session.ID, &session.UserID, &session.Title, &session.CreatedAt)

	if err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"Error": "Chat session not found",
		})
		return
	}

	messages, err := h.getMessages(session.ID)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"Error": "Failed to load messages",
		})
		return
	}

	sessions, _ := h.getChatSessions(user.ID)

	c.HTML(http.StatusOK, "chat-messages.html", gin.H{
		"User":         user,
		"Session":      session,
		"Messages":     messages,
		"ChatSessions": sessions,
	})
}

func (h *ChatHandler) SendMessage(c *gin.Context) {
	user := c.MustGet("user").(models.User)
	sessionID := c.PostForm("session_id")
	content := strings.TrimSpace(c.PostForm("message"))

	if content == "" {
		c.Status(http.StatusBadRequest)
		return
	}

	sessionUUID, err := uuid.Parse(sessionID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid session ID"})
		return
	}

	var session models.ChatSession
	err = h.db.QueryRow(
		"SELECT id FROM chat_sessions WHERE id = $1 AND user_id = $2",
		sessionUUID, user.ID,
	).Scan(&session.ID)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Session not found"})
		return
	}

	userMsgID := uuid.New()
	_, err = h.db.Exec(
		"INSERT INTO messages (id, chat_session_id, role, content) VALUES ($1, $2, $3, $4)",
		userMsgID, sessionUUID, "user", content,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save message"})
		return
	}

	var userMsg models.Message
	h.db.QueryRow(
		"SELECT id, chat_session_id, role, content, created_at FROM messages WHERE id = $1",
		userMsgID,
	).Scan(&userMsg.ID, &userMsg.ChatSessionID, &userMsg.Role, &userMsg.Content, &userMsg.CreatedAt)

	c.HTML(http.StatusOK, "message.html", gin.H{"Message": userMsg})

	go h.generateAndSaveResponse(sessionUUID, content)

	rows, _ := h.db.Query("SELECT COUNT(*) FROM messages WHERE chat_session_id = $1", sessionUUID)
	var count int
	if rows.Next() {
		rows.Scan(&count)
	}
	rows.Close()

	if count <= 2 {
		title := content
		if len(title) > 50 {
			title = title[:50] + "..."
		}
		h.db.Exec("UPDATE chat_sessions SET title = $1 WHERE id = $2", title, sessionUUID)
	}
}

func (h *ChatHandler) GetLatestMessage(c *gin.Context) {
	sessionID := c.Query("session_id")

	sessionUUID, err := uuid.Parse(sessionID)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	var msg models.Message
	err = h.db.QueryRow(`
		SELECT id, chat_session_id, role, content, created_at
		FROM messages
		WHERE chat_session_id = $1 AND role = 'assistant'
		ORDER BY created_at DESC
		LIMIT 1
	`, sessionUUID).Scan(&msg.ID, &msg.ChatSessionID, &msg.Role, &msg.Content, &msg.CreatedAt)

	if err != nil {
		c.Status(http.StatusNoContent)
		return
	}

	c.HTML(http.StatusOK, "message.html", gin.H{"Message": msg})
}

func (h *ChatHandler) generateAndSaveResponse(sessionID uuid.UUID, userMessage string) {
	var response string

	if h.llmClient.IsConfigured() {
		resp, err := h.llmClient.GenerateStupidResponse(userMessage)
		if err != nil {
			response = h.llmClient.GetFallbackResponse(userMessage)
		} else {
			response = resp
		}
	} else {
		response = h.llmClient.GetFallbackResponse(userMessage)
	}

	assistantMsgID := uuid.New()
	h.db.Exec(
		"INSERT INTO messages (id, chat_session_id, role, content) VALUES ($1, $2, $3, $4)",
		assistantMsgID, sessionID, "assistant", response,
	)

	h.db.Exec("UPDATE chat_sessions SET updated_at = CURRENT_TIMESTAMP WHERE id = $1", sessionID)
}

func (h *ChatHandler) getChatSessions(userID uuid.UUID) ([]models.ChatSession, error) {
	rows, err := h.db.Query(`
		SELECT id, user_id, title, created_at, updated_at
		FROM chat_sessions
		WHERE user_id = $1
		ORDER BY updated_at DESC
	`, userID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []models.ChatSession
	for rows.Next() {
		var session models.ChatSession
		err := rows.Scan(&session.ID, &session.UserID, &session.Title, &session.CreatedAt, &session.UpdatedAt)
		if err != nil {
			continue
		}
		sessions = append(sessions, session)
	}

	return sessions, nil
}

func (h *ChatHandler) getMessages(sessionID uuid.UUID) ([]models.Message, error) {
	rows, err := h.db.Query(`
		SELECT id, chat_session_id, role, content, created_at
		FROM messages
		WHERE chat_session_id = $1
		ORDER BY created_at ASC
	`, sessionID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []models.Message
	for rows.Next() {
		var msg models.Message
		err := rows.Scan(&msg.ID, &msg.ChatSessionID, &msg.Role, &msg.Content, &msg.CreatedAt)
		if err != nil {
			continue
		}
		messages = append(messages, msg)
	}

	return messages, nil
}
