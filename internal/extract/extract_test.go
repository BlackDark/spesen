package extract

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/blackdark/spesen/internal/app"
	"github.com/blackdark/spesen/internal/calc"
)

const hotelAnswer = `{"date":"2026-05-04","supplier":" Hotel Beispiel ","currency":"eur","gross":"133.17","cost_type":"lodging","vat":[{"rate":"7","gross":"117.70"},{"rate":"19%","gross":"15.47"}],"recipient":"Example Company GmbH","uncertain":["supplier"]}`

var hotel = &app.Suggestion{
	Date: "2026-05-04", Supplier: "Hotel Beispiel", Currency: "EUR", GrossMinor: 13317, CostType: calc.CostLodging,
	VAT:       []calc.VATPortion{{GrossMinor: 11770, RateBP: 700, Country: "DE"}, {GrossMinor: 1547, RateBP: 1900, Country: "DE"}},
	Recipient: "Example Company GmbH",
	Uncertain: []string{"supplier"},
}

func TestParseAnswerKeepsPlausibleValues(t *testing.T) {
	for _, c := range []struct {
		name, answer string
		want         app.Suggestion
	}{
		{"all values", hotelAnswer, *hotel},
		{"code fence", "```json\n" + hotelAnswer + "\n```", *hotel},
		{"nothing readable", `{"date":null,"supplier":null,"currency":null,"gross":null,"cost_type":null,"vat":[],"uncertain":[]}`, app.Suggestion{}},
		{"currency without minor unit", `{"currency":"JPY","gross":"1200"}`, app.Suggestion{Currency: "JPY", GrossMinor: 1200}},
		{"currency with three decimals", `{"currency":"KWD","gross":"1.234"}`, app.Suggestion{Currency: "KWD", GrossMinor: 1234}},
		{"too many decimals", `{"currency":"EUR","gross":"1.234"}`, app.Suggestion{Uncertain: []string{"amount"}}},
		{"amount without currency", `{"gross":"12.50"}`, app.Suggestion{Uncertain: []string{"amount"}}},
		{"negative amount", `{"currency":"EUR","gross":"-5.00"}`, app.Suggestion{Uncertain: []string{"amount"}}},
		{"impossible date", `{"date":"2026-02-30"}`, app.Suggestion{Uncertain: []string{"date"}}},
		{"unknown cost type", `{"cost_type":"car"}`, app.Suggestion{}},
		{"VAT does not add up", `{"currency":"EUR","gross":"10.00","vat":[{"rate":"19","gross":"9.00"}]}`, app.Suggestion{Currency: "EUR", GrossMinor: 1000, Uncertain: []string{"vat"}}},
		{"foreign VAT rate", `{"currency":"EUR","gross":"10.00","vat":[{"rate":"20","gross":"10.00"}]}`, app.Suggestion{Currency: "EUR", GrossMinor: 1000, Uncertain: []string{"vat"}}},
		{"unknown uncertain field", `{"uncertain":["total"]}`, app.Suggestion{}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := parseAnswer(c.answer)
			if err != nil || !reflect.DeepEqual(*got, c.want) {
				t.Errorf("got %+v, %v; want %+v", got, err, c.want)
			}
		})
	}
	if _, err := parseAnswer("Sorry, secret receipt text"); err == nil || strings.Contains(err.Error(), "secret") {
		t.Errorf("error = %v", err)
	}
}

type request struct {
	path   string
	header http.Header
	body   string
}

// provider answers with the given statuses in turn, the last one repeatedly.
func provider(t *testing.T, reply any, statuses ...int) (string, *[]request) {
	t.Helper()
	var got []request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body json.RawMessage
		_ = json.NewDecoder(r.Body).Decode(&body)
		status := http.StatusOK
		if len(statuses) > 0 {
			status = statuses[min(len(got), len(statuses)-1)]
		}
		got = append(got, request{r.URL.Path, r.Header.Clone(), string(body)})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(reply)
	}))
	t.Cleanup(srv.Close)
	return srv.URL, &got
}

func claudeReply(stop, text string) any {
	return map[string]any{"type": "message", "role": "assistant", "stop_reason": stop, "content": []any{map[string]any{"type": "text", "text": text}}}
}

func geminiReply(text string) any {
	return map[string]any{"candidates": []any{map[string]any{"content": map[string]any{"parts": []any{map[string]any{"text": text}}}}}}
}

func openAIReply(text string) any {
	return map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": text}}}}
}

func TestProvidersReadReceipts(t *testing.T) {
	for _, c := range []struct {
		config       Config
		reply        any
		path, header string
		key, label   string
		image, pdf   string
	}{
		{Config{Provider: "claude"}, claudeReply("end_turn", hotelAnswer), "/v1/messages", "Authorization", "Bearer key", "Claude (claude-opus-5-5)", `"media_type":"image/jpeg"`, `"type":"document"`},
		{Config{Provider: "gemini"}, geminiReply(hotelAnswer), "/v1beta/models/gemini-flash-latest:generateContent", "X-Goog-Api-Key", "key", "Gemini (gemini-flash-latest)", `"mimeType":"image/jpeg"`, `"mimeType":"application/pdf"`},
		{Config{Provider: "openai", Model: "vision"}, openAIReply(hotelAnswer), "/chat/completions", "Authorization", "Bearer key", "vision", `data:image/jpeg;base64,`, `"file_data":"data:application/pdf;base64,`},
	} {
		t.Run(c.config.Provider, func(t *testing.T) {
			url, requests := provider(t, c.reply)
			c.config.BaseURL, c.config.APIKey = url, "key"
			reader, err := New(c.config)
			if err != nil || reader.Label() != c.label {
				t.Fatalf("reader %v, %v", reader, err)
			}
			for mime, want := range map[string]string{"image/jpeg": c.image, "application/pdf": c.pdf} {
				got, err := reader.Read(context.Background(), mime, []byte("file"))
				if err != nil || !reflect.DeepEqual(got, hotel) {
					t.Errorf("%s: %+v, %v", mime, got, err)
				}
				r := (*requests)[len(*requests)-1]
				if r.path != c.path || r.header.Get(c.header) != c.key {
					t.Errorf("%s: request to %s with key %q", mime, r.path, r.header.Get(c.header))
				}
				if !strings.Contains(r.body, want) || !strings.Contains(r.body, "ZmlsZQ==") {
					t.Errorf("%s: body %s", mime, r.body)
				}
			}
		})
	}
}

func TestProvidersPing(t *testing.T) {
	for name, reply := range map[string]any{
		"claude": claudeReply("end_turn", "OK"),
		"gemini": geminiReply("OK"),
		"openai": openAIReply("OK"),
	} {
		t.Run(name, func(t *testing.T) {
			url, requests := provider(t, reply, http.StatusOK, http.StatusUnauthorized)
			reader, err := New(Config{Provider: name, APIKey: "key", Model: "m", BaseURL: url})
			if err != nil {
				t.Fatal(err)
			}
			if err := reader.Ping(context.Background()); err != nil {
				t.Error(err)
			}
			if body := (*requests)[0].body; !strings.Contains(body, pingPrompt) || strings.Contains(body, "cost_type") || strings.Contains(body, `"format"`) {
				t.Errorf("body %s", body)
			}
			if err := reader.Ping(context.Background()); err == nil || err.Error() != "api: status 401" {
				t.Errorf("wrong key: %v", err)
			}
		})
	}
}

func TestProvidersReportErrorsWithoutContent(t *testing.T) {
	waits := retryWaits
	retryWaits = []time.Duration{0}
	t.Cleanup(func() { retryWaits = waits })
	for _, name := range []string{"claude", "gemini", "openai"} {
		t.Run(name, func(t *testing.T) {
			url, _ := provider(t, map[string]any{"error": map[string]any{"message": "secret receipt text"}}, http.StatusBadRequest)
			reader, err := New(Config{Provider: name, APIKey: "key", Model: "m", BaseURL: url})
			if err != nil {
				t.Fatal(err)
			}
			if _, err = reader.Read(context.Background(), "image/jpeg", []byte("file")); err == nil || err.Error() != "api: status 400" {
				t.Errorf("error = %v", err)
			}
		})
	}
	t.Run("rate limit is retried", func(t *testing.T) {
		url, requests := provider(t, openAIReply(hotelAnswer), http.StatusTooManyRequests, http.StatusOK)
		reader, _ := New(Config{Provider: "openai", Model: "m", BaseURL: url})
		if _, err := reader.Read(context.Background(), "image/jpeg", nil); err != nil || len(*requests) != 2 {
			t.Errorf("%d requests, %v", len(*requests), err)
		}
		if h := (*requests)[0].header; h.Get("Authorization") != "" {
			t.Error("sent an authorization header without a key")
		}
	})
}

func TestProvidersDecline(t *testing.T) {
	for name, reply := range map[string]any{
		"claude": claudeReply("refusal", ""),
		"gemini": map[string]any{"promptFeedback": map[string]any{"blockReason": "OTHER"}},
		"openai": openAIReply(""),
	} {
		t.Run(name, func(t *testing.T) {
			url, _ := provider(t, reply)
			reader, _ := New(Config{Provider: name, APIKey: "key", Model: "m", BaseURL: url})
			if _, err := reader.Read(context.Background(), "image/jpeg", nil); !errors.Is(err, errDeclined) {
				t.Errorf("error = %v", err)
			}
		})
	}
}
