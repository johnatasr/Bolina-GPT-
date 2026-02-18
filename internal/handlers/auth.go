package handlers

import (
	"bolina-chat/internal/models"
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AuthHandler struct {
	db *sql.DB
}

func NewAuthHandler(db *sql.DB) *AuthHandler {
	return &AuthHandler{db: db}
}

func (h *AuthHandler) ShowLogin(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", gin.H{
		"Title": "Bolina - The Worst AI Assistant",
	})
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req struct {
		Name  string `form:"name" binding:"required"`
		Email string `form:"email" binding:"required,email"`
	}

	if err := c.ShouldBind(&req); err != nil {
		c.HTML(http.StatusBadRequest, "login.html", gin.H{
			"Error": "Please provide a valid name and email",
		})
		return
	}

	var existingUser models.User
	err := h.db.QueryRow("SELECT id, token FROM users WHERE email = $1", req.Email).
		Scan(&existingUser.ID, &existingUser.Token)

	if err == nil {
		c.SetCookie("bolina_token", existingUser.Token, 86400*30, "/", "", false, true)
		c.Redirect(http.StatusFound, "/chat")
		return
	}

	if err != sql.ErrNoRows {
		c.HTML(http.StatusInternalServerError, "login.html", gin.H{
			"Error": "Something went wrong. Please try again.",
		})
		return
	}

	token := uuid.New().String()

	var userID uuid.UUID
	err = h.db.QueryRow(
		"INSERT INTO users (name, email, token) VALUES ($1, $2, $3) RETURNING id",
		req.Name, req.Email, token,
	).Scan(&userID)

	if err != nil {
		c.HTML(http.StatusInternalServerError, "login.html", gin.H{
			"Error": "Failed to create account. Please try again.",
		})
		return
	}

	c.SetCookie("bolina_token", token, 86400*30, "/", "", false, true)
	c.Redirect(http.StatusFound, "/chat")
}

func (h *AuthHandler) LoginWithToken(c *gin.Context) {
	token := c.PostForm("token")
	if token == "" {
		c.HTML(http.StatusBadRequest, "login.html", gin.H{
			"Error": "Please provide your access token",
		})
		return
	}

	var user models.User
	err := h.db.QueryRow("SELECT id FROM users WHERE token = $1", token).Scan(&user.ID)
	if err != nil {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{
			"Error": "Invalid token. Please check and try again.",
		})
		return
	}

	c.SetCookie("bolina_token", token, 86400*30, "/", "", false, true)
	c.Redirect(http.StatusFound, "/chat")
}

func (h *AuthHandler) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie("bolina_token")
		if err != nil {
			c.Redirect(http.StatusFound, "/")
			c.Abort()
			return
		}

		var user models.User
		err = h.db.QueryRow(
			"SELECT id, name, email, token FROM users WHERE token = $1",
			token,
		).Scan(&user.ID, &user.Name, &user.Email, &user.Token)

		if err != nil {
			c.SetCookie("bolina_token", "", -1, "/", "", false, true)
			c.Redirect(http.StatusFound, "/")
			c.Abort()
			return
		}

		c.Set("user", user)
		c.Next()
	}
}

func (h *AuthHandler) Logout(c *gin.Context) {
	c.SetCookie("bolina_token", "", -1, "/", "", false, true)
	c.Redirect(http.StatusFound, "/")
}
