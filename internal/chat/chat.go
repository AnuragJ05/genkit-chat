package chat

import (
	"context"
	"database/sql"
	"strings"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/googlegenai"
)

type ChatService struct {
	DB  *sql.DB
	G   *genkit.Genkit
	Ctx context.Context
}

func NewChatService(ctx context.Context, db *sql.DB, apiKey string) *ChatService {
	g := genkit.Init(ctx,
		genkit.WithPlugins(&googlegenai.GoogleAI{APIKey: apiKey}),
		genkit.WithDefaultModel("googleai/gemini-2.5-flash"),
	)
	return &ChatService{DB: db, G: g, Ctx: ctx}
}

func (c *ChatService) GetHistory(userID int) ([]string, error) {
	rows, err := c.DB.Query("SELECT sender, message FROM chat_history WHERE user_id=$1 ORDER BY created_at", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	history := []string{}
	for rows.Next() {
		var sender, message string
		rows.Scan(&sender, &message)
		history = append(history, sender+": "+message)
	}
	return history, nil
}

func (c *ChatService) SendMessage(userID int, message string) (string, error) {
	// Save user message
	c.DB.Exec("INSERT INTO chat_history (user_id, sender, message) VALUES ($1,$2,$3)", userID, "User", message)

	// Build prompt
	history, _ := c.GetHistory(userID)
	prompt := "You are a helpful assistant. Continue the conversation below:\n\n"
	for _, msg := range history {
		prompt += msg + "\n"
	}
	prompt += "Bot:"

	resp, err := genkit.Generate(c.Ctx, c.G, ai.WithPrompt(prompt))
	if err != nil {
		return "", err
	}
	reply := strings.TrimSpace(resp.Text())
	if reply == "" {
		reply = "(no response)"
	}

	// Save bot reply
	c.DB.Exec("INSERT INTO chat_history (user_id, sender, message) VALUES ($1,$2,$3)", userID, "Bot", reply)
	return reply, nil
}
