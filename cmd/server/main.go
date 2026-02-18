package main

import (
	"bolina-chat/internal/database"
	"bolina-chat/internal/handlers"
	"bolina-chat/internal/llm"
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "bolina")
	dbPassword := getEnv("DB_PASSWORD", "bolina")
	dbName := getEnv("DB_NAME", "bolina")

	db, err := database.New(dbHost, dbPort, dbUser, dbPassword, dbName)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.InitSchema(); err != nil {
		log.Fatalf("Failed to initialize database schema: %v", err)
	}

	llmClient := llm.New()
	if !llmClient.IsConfigured() {
		log.Println("⚠️  Warning: LLM not configured. Set OPENAI_API_KEY or OPENROUTER_API_KEY environment variable.")
		log.Println("⚠️  Using fallback responses for now.")
	}

	router := gin.Default()

	router.LoadHTMLGlob("templates/*")

	router.Static("/static", "./static")

	authHandler := handlers.NewAuthHandler(db.DB)
	chatHandler := handlers.NewChatHandler(db.DB, llmClient)

	router.GET("/", authHandler.ShowLogin)
	router.POST("/register", authHandler.Register)
	router.POST("/login", authHandler.LoginWithToken)
	router.GET("/logout", authHandler.Logout)

	authorized := router.Group("/")
	authorized.Use(authHandler.AuthMiddleware())
	{
		authorized.GET("/chat", chatHandler.ShowChatPage)
		authorized.POST("/chat/new", chatHandler.CreateSession)
		authorized.GET("/chat/session", chatHandler.GetSession)
		authorized.POST("/chat/send", chatHandler.SendMessage)
		authorized.GET("/chat/poll", chatHandler.GetLatestMessage)
	}

	port := getEnv("PORT", "8080")
	log.Printf("🚀 Bolina Chat Server starting on port %s", port)
	log.Printf("🌐 Visit http://localhost:%s", port)

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
