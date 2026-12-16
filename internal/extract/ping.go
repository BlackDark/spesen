package extract

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

const pingPrompt = "Connection test. Reply with OK."

// Ping implements app.ReceiptReader.
func (c *claude) Ping(ctx context.Context) error {
	_, err := c.ask(ctx, anthropic.BetaJSONOutputFormatParam{}, anthropic.NewBetaTextBlock(pingPrompt))
	return err
}

// Ping implements app.ReceiptReader.
func (g *gemini) Ping(ctx context.Context) error {
	_, err := g.ask(ctx, map[string]any{
		"contents": []any{map[string]any{"role": "user", "parts": []any{map[string]any{"text": pingPrompt}}}},
	})
	return err
}

// Ping implements app.ReceiptReader.
func (o *openAI) Ping(ctx context.Context) error {
	_, err := o.ask(ctx, map[string]any{
		"messages": []any{map[string]any{"role": "user", "content": pingPrompt}},
	})
	return err
}
