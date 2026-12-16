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

// Read implements app.ReceiptReader.
func (c *claude) Read(ctx context.Context, mime string, data []byte) (*app.Suggestion, error) {
	encoded := base64.StdEncoding.EncodeToString(data)
	file := anthropic.NewBetaImageBlock(anthropic.BetaBase64ImageSourceParam{Data: encoded, MediaType: anthropic.BetaBase64ImageSourceMediaType(mime)})
	if mime == "application/pdf" {
		file = anthropic.NewBetaDocumentBlock(anthropic.BetaBase64PDFSourceParam{Data: encoded})
	}
	text, err := c.ask(ctx, anthropic.BetaJSONOutputFormatParam{Schema: schema}, file, anthropic.NewBetaTextBlock(prompt))
	if err != nil {
		return nil, err
	}
	return parseAnswer(text)
}

// ask sends a message to the configured model and returns its answer. A
// request Claude declines is answered by the fallback model the API picks,
// where the model has one.
func (c *claude) ask(ctx context.Context, format anthropic.BetaJSONOutputFormatParam, content ...anthropic.BetaContentBlockParamUnion) (string, error) {
	resp, err := c.client.Beta.Messages.New(ctx, anthropic.BetaMessageNewParams{
		Model:     c.model,
		MaxTokens: 16000,
		OutputConfig: anthropic.BetaOutputConfigParam{
			Effort: anthropic.BetaOutputConfigEffortLow,
			Format: format,
		},
		Betas:     []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
		Fallbacks: anthropic.BetaFallbacksParamOfDefault(),
		Messages:  []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(content...)},
	})
	if apiErr, ok := errors.AsType[*anthropic.Error](err); ok {
		return "", fmt.Errorf("api: status %d", apiErr.StatusCode)
	}
	if err != nil {
		return "", err
	}
	if resp.StopReason == anthropic.BetaStopReasonRefusal {
		return "", errDeclined
	}
	var text strings.Builder
	for _, block := range resp.Content {
		if t, ok := block.AsAny().(anthropic.BetaTextBlock); ok {
			text.WriteString(t.Text)
		}
	}
	return text.String(), nil
}
