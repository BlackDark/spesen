package extract

import (
	"cmp"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/blackdark/spesen/internal/app"
)

type claude struct {
	client anthropic.Client
	model  string
}

func newClaude(c Config) *claude {
	opts := []option.RequestOption{option.WithAPIKey(c.APIKey), option.WithMaxRetries(4)}
	if c.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(c.BaseURL))
	}
	return &claude{client: anthropic.NewClient(opts...), model: cmp.Or(c.Model, "claude-opus-5-5")}
}

func (c *claude) Label() string { return "Claude (" + c.model + ")" }

// Read implements app.ReceiptReader. A request Claude declines is answered by
// the fallback model the API picks, where the model has one.
func (c *claude) Read(ctx context.Context, mime string, data []byte) (*app.Suggestion, error) {
	encoded := base64.StdEncoding.EncodeToString(data)
	file := anthropic.NewBetaImageBlock(anthropic.BetaBase64ImageSourceParam{Data: encoded, MediaType: anthropic.BetaBase64ImageSourceMediaType(mime)})
	if mime == "application/pdf" {
		file = anthropic.NewBetaDocumentBlock(anthropic.BetaBase64PDFSourceParam{Data: encoded})
	}
	resp, err := c.client.Beta.Messages.New(ctx, anthropic.BetaMessageNewParams{
		Model:     c.model,
		MaxTokens: 16000,
		OutputConfig: anthropic.BetaOutputConfigParam{
			Effort: anthropic.BetaOutputConfigEffortLow,
			Format: anthropic.BetaJSONOutputFormatParam{Schema: schema},
		},
		Betas:     []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
		Fallbacks: anthropic.BetaFallbacksParamOfDefault(),
		Messages:  []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(file, anthropic.NewBetaTextBlock(prompt))},
	})
	if apiErr, ok := errors.AsType[*anthropic.Error](err); ok {
		return nil, fmt.Errorf("api: status %d", apiErr.StatusCode)
	}
	if err != nil {
		return nil, err
	}
	if resp.StopReason == anthropic.BetaStopReasonRefusal {
		return nil, errDeclined
	}
	var text strings.Builder
	for _, block := range resp.Content {
		if t, ok := block.AsAny().(anthropic.BetaTextBlock); ok {
			text.WriteString(t.Text)
		}
	}
	return parseAnswer(text.String())
}
