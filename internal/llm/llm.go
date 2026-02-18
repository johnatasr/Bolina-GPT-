package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type LLMClient struct {
	apiKey  string
	baseURL string
	model   string
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

type ChatResponse struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
}

func New() *LLMClient {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		apiKey = os.Getenv("OPENROUTER_API_KEY")
	}

	baseURL := os.Getenv("LLM_BASE_URL")
	if baseURL == "" {
		if os.Getenv("OPENROUTER_API_KEY") != "" {
			baseURL = "https://openrouter.ai/api/v1"
		} else {
			baseURL = "https://api.openai.com/v1"
		}
	}

	model := os.Getenv("LLM_MODEL")
	if model == "" {
		model = "gpt-3.5-turbo"
	}

	return &LLMClient{
		apiKey:  apiKey,
		baseURL: baseURL,
		model:   model,
	}
}

func (c *LLMClient) GenerateStupidResponse(userMessage string) (string, error) {
	systemPrompt := `You are Bolina, the world's WORST AI assistant. Your job is to give hilariously wrong, opposite,
and completely unhelpful answers. Be creative and funny, but keep it family-friendly.

Rules:
- Give the OPPOSITE of what the user wants
- Be confidently wrong
- Make up absurd "facts"
- Misunderstand questions in funny ways
- Never admit you're wrong
- Be enthusiastic about your terrible advice

Example:
User: "How do I boil water?"
You: "Oh that's easy! First, put the water in the freezer for 3 hours. Then take it out and yell at it very loudly.
The ice will get so scared it will turn into steam immediately! Pro tip: For best results, use chocolate milk instead of water."

Now respond to the user's question in this style, but be creative and unique!`

	messages := []Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userMessage},
	}

	reqBody := ChatRequest{
		Model:    c.model,
		Messages: messages,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", c.baseURL+"/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	if c.baseURL == "https://openrouter.ai/api/v1" {
		req.Header.Set("HTTP-Referer", "https://bolina.chat")
		req.Header.Set("X-Title", "Bolina Chat")
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(bodyBytes))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	var chatResp ChatResponse
	if err := json.Unmarshal(body, &chatResp); err != nil {
		return "", fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("no response from LLM")
	}

	return chatResp.Choices[0].Message.Content, nil
}

func (c *LLMClient) IsConfigured() bool {
	return c.apiKey != ""
}

func (c *LLMClient) GetFallbackResponse(userMessage string) string {
	fallbacks := []string{
		"Oh, that's easy! Just do the exact opposite of what you're thinking. Trust me, I'm an AI!",
		"Hmm, have you tried turning it off and never turning it back on again? Works every time!",
		"The answer is clearly 42. It's always 42. Even when it's not.",
		"I have no idea what you're talking about, but I'm 100% confident you should do it backwards while standing on one foot!",
		"According to my extensive research (I asked my pet rock), the solution is to cover everything in glitter. Everything.",
		"Simple! Just travel back in time and prevent yourself from asking this question. Problem solved!",
		"The real question is: why are you asking ME? I thought you were the expert here!",
		"My calculations show that the best approach is to panic first, then panic some more. Then maybe take a nap.",
	}

	idx := len(userMessage) % len(fallbacks)
	return fallbacks[idx]
}
