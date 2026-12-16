package extract

import (
	"cmp"
	"context"
	"encoding/base64"
	"net/http"
	"strings"

	"github.com/blackdark/spesen/internal/app"
)

// openAI calls the chat completions endpoint of an OpenAI-compatible API such
// as OpenRouter or a local Ollama.
type openAI struct {
	apiKey, model, baseURL string
}

func newOpenAI(c Config) *openAI {
	return &openAI{apiKey: c.APIKey, model: c.Model, baseURL: strings.TrimRight(cmp.Or(c.BaseURL, "https://api.openai.com/v1"), "/")}
}

func (o *openAI) Label() string {
	if o.baseURL == "https://api.openai.com/v1" {
		return "OpenAI (" + o.model + ")"
	}
	return o.model
}

type openAIResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

// Read implements app.ReceiptReader.
func (o *openAI) Read(ctx context.Context, mime string, data []byte) (*app.Suggestion, error) {
	dataURL := "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
	file := map[string]any{"type": "image_url", "image_url": map[string]any{"url": dataURL}}
	if mime == "application/pdf" {
		file = map[string]any{"type": "file", "file": map[string]any{"filename": "receipt.pdf", "file_data": dataURL}}
	}
	text, err := o.ask(ctx, map[string]any{
		"messages": []any{map[string]any{"role": "user", "content": []any{
			file,
			map[string]any{"type": "text", "text": prompt},
		}}},
		"response_format": map[string]any{
			"type":        "json_schema",
			"json_schema": map[string]any{"name": "receipt", "strict": true, "schema": schema},
		},
	})
	if err != nil {
		return nil, err
	}
	return parseAnswer(text)
}

// ask sends a chat completion to the configured model and returns its answer.
func (o *openAI) ask(ctx context.Context, body map[string]any) (string, error) {
	body["model"] = o.model
	header := http.Header{}
	if o.apiKey != "" {
		header.Set("Authorization", "Bearer "+o.apiKey)
	}
	var resp openAIResponse
	if err := postJSON(ctx, o.baseURL+"/chat/completions", header, body, &resp); err != nil {
		return "", err
	}
	if len(resp.Choices) == 0 || resp.Choices[0].Message.Content == "" {
		return "", errDeclined
	}
	return resp.Choices[0].Message.Content, nil
}
