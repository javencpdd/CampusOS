package provider

import (
	"context"
	"encoding/json"
	"mime"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/inference/api"
	"github.com/campusos/CampusOS/internal/domains/inference/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/outbound"
)

type completion struct {
	Choices []struct {
		Message struct {
			Role         string            `json:"role"`
			Content      string            `json:"content"`
			ToolCalls    []json.RawMessage `json:"tool_calls"`
			FunctionCall *json.RawMessage  `json:"function_call"`
		} `json:"message"`
		Finish string `json:"finish_reason"`
	} `json:"choices"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type request struct {
	Model     string    `json:"model"`
	Messages  []message `json:"messages"`
	MaxTokens int       `json:"max_tokens"`
	Stream    bool      `json:"stream"`
}

func (c *Catalog) Encode(target api.Target, prompt string, limit int) ([]byte, error) {
	return json.Marshal(request{
		Model: target.Model, MaxTokens: limit,
		Messages: []message{{Role: "user", Content: prompt}},
	})
}

func (c *Catalog) Send(ctx context.Context, id uuid.UUID, target api.Target, data []byte) (string, error) {
	for _, e := range c.entries {
		if !e.target.Ready || e.target != target {
			continue
		}
		headers := http.Header{}
		headers.Set("Content-Type", "application/json")
		headers.Set("Accept", "application/json")
		headers.Set("X-Request-ID", id.String())
		headers.Set("Idempotency-Key", id.String())
		if e.token != "" {
			headers.Set("Authorization", "Bearer "+e.token)
		}
		res, err := outbound.Post(ctx, e.url, data, headers, 128<<10)
		if err != nil || res.Status >= 500 || res.Status == 408 {
			return "", api.ErrUnknown
		}
		if res.Status != 200 {
			return "", api.ErrProvider
		}
		content, _, err := mime.ParseMediaType(res.ContentType)
		var reply completion
		if err != nil || content != "application/json" || !decodeCompletion(res.Body, &reply) || len(reply.Choices) != 1 {
			return "", api.ErrUnknown
		}
		choice := reply.Choices[0]
		text := strings.TrimSpace(choice.Message.Content)
		if choice.Message.Role != "assistant" || choice.Finish != "stop" || choice.Message.FunctionCall != nil || len(choice.Message.ToolCalls) != 0 ||
			len(text) > 32768 || !domain.ValidModelText(choice.Message.Content) || e.token != "" && strings.Contains(text, e.token) {
			return "", api.ErrUnknown
		}
		return text, nil
	}
	return "", api.ErrUnavailable
}
