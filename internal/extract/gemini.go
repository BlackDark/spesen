package extract

import (
	"cmp"
	"context"
	"encoding/base64"
	"net/http"
	"net/url"
	"strings"

	"github.com/blackdark/spesen/internal/app"
)

type gemini struct {
	apiKey, model, baseURL string
}

func newGemini(c Config) *gemini {
	return &gemini{
		apiKey: c.APIKey, model: cmp.Or(c.Model, "gemini-flash-latest"),
		baseURL: strings.TrimRight(cmp.Or(c.BaseURL, "https://generativelanguage.googleapis.com"), "/"),
	}
}

func (g *gemini) Label() string { return "Gemini (" + g.model + ")" }

func geminiText(hint string, nullable bool) map[string]any {
	return map[string]any{"type": "STRING", "nullable": nullable, "description": hint}
}

// geminiSchema is the answer schema in the API's OpenAPI subset.
var geminiSchema = map[string]any{
	"type": "OBJECT",
	"properties": map[string]any{
		"date":      geminiText(dateHint, true),
		"supplier":  geminiText(nameHint, true),
		"currency":  geminiText(currencyHint, true),
		"gross":     geminiText(amountHint, true),
		"cost_type": map[string]any{"type": "STRING", "nullable": true, "enum": costTypes, "description": costTypeHint},
		"vat": map[string]any{"type": "ARRAY", "items": map[string]any{
			"type":       "OBJECT",
			"properties": map[string]any{"rate": geminiText(rateHint, false), "gross": geminiText(amountHint, false)},
			"required":   []string{"rate", "gross"},
		}},
		"recipient": geminiText(nameHint, true),
		"uncertain": map[string]any{"type": "ARRAY", "items": map[string]any{"type": "STRING", "enum": uncertainFields}},
	},
	"required": schema["required"],
}

type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

// Read implements app.ReceiptReader.
func (g *gemini) Read(ctx context.Context, mime string, data []byte) (*app.Suggestion, error) {
	text, err := g.ask(ctx, map[string]any{
		"contents": []any{map[string]any{"role": "user", "parts": []any{
			map[string]any{"inlineData": map[string]any{"mimeType": mime, "data": base64.StdEncoding.EncodeToString(data)}},
			map[string]any{"text": prompt},
		}}},
		"generationConfig": map[string]any{"responseMimeType": "application/json", "responseSchema": geminiSchema},
	})
	if err != nil {
		return nil, err
	}
	return parseAnswer(text)
}

// ask sends a request to the configured model and returns its answer.
func (g *gemini) ask(ctx context.Context, body map[string]any) (string, error) {
	var resp geminiResponse
	endpoint := g.baseURL + "/v1beta/models/" + url.PathEscape(g.model) + ":generateContent"
	if err := postJSON(ctx, endpoint, http.Header{"X-Goog-Api-Key": {g.apiKey}}, body, &resp); err != nil {
		return "", err
	}
	var text strings.Builder
	for _, c := range resp.Candidates {
		for _, p := range c.Content.Parts {
			text.WriteString(p.Text)
		}
	}
	if text.Len() == 0 {
		return "", errDeclined
	}
	return text.String(), nil
}
