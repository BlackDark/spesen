package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestS3Config(t *testing.T) {
	secretFile := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(secretFile, []byte("secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	complete := map[string]string{
		"SPESEN_S3_ENDPOINT": "https://s3.example.com", "SPESEN_S3_REGION": "eu-central-1", "SPESEN_S3_BUCKET": "spesen",
		"SPESEN_S3_ACCESS_KEY_ID": "id", "SPESEN_S3_SECRET_ACCESS_KEY_FILE": secretFile,
	}
	for _, c := range []struct {
		name    string
		change  map[string]string
		problem string
	}{
		{name: "complete"},
		{"missing bucket", map[string]string{"SPESEN_S3_BUCKET": ""}, "SPESEN_S3_BUCKET"},
		{"missing endpoint", map[string]string{"SPESEN_S3_ENDPOINT": ""}, "SPESEN_S3_ENDPOINT"},
		{"endpoint without scheme", map[string]string{"SPESEN_S3_ENDPOINT": "s3.example.com"}, "SPESEN_S3_ENDPOINT"},
		{"endpoint with bucket path", map[string]string{"SPESEN_S3_ENDPOINT": "https://s3.example.com/spesen"}, "SPESEN_S3_ENDPOINT"},
	} {
		t.Run(c.name, func(t *testing.T) {
			for k, v := range complete {
				t.Setenv(k, v)
			}
			for k, v := range c.change {
				t.Setenv(k, v)
			}
			cfg, err := LoadConfig()
			if c.problem == "" {
				if err != nil || cfg.S3 == nil || cfg.S3.SecretKey != "secret" {
					t.Fatalf("config %+v, %v", cfg.S3, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), c.problem) {
				t.Errorf("error = %v, want %s", err, c.problem)
			}
		})
	}
	t.Run("unset", func(t *testing.T) {
		if cfg, err := LoadConfig(); err != nil || cfg.S3 != nil {
			t.Errorf("config %+v, %v", cfg.S3, err)
		}
	})
}

func TestExtractConfig(t *testing.T) {
	for _, c := range []struct {
		name    string
		env     map[string]string
		on      bool
		problem string
	}{
		{name: "unset"},
		{name: "claude", env: map[string]string{"PROVIDER": "claude", "API_KEY": "k"}, on: true},
		{name: "local model without a key", env: map[string]string{"PROVIDER": "openai", "MODEL": "vision", "BASE_URL": "http://ollama:11434/v1"}, on: true},
		{name: "key without provider", env: map[string]string{"API_KEY": "k"}, problem: "SPESEN_EXTRACT_PROVIDER"},
		{name: "unknown provider", env: map[string]string{"PROVIDER": "other"}, problem: "SPESEN_EXTRACT_PROVIDER"},
		{name: "claude without a key", env: map[string]string{"PROVIDER": "claude"}, problem: "SPESEN_EXTRACT_API_KEY"},
		{name: "openai without a model", env: map[string]string{"PROVIDER": "openai", "API_KEY": "k"}, problem: "SPESEN_EXTRACT_MODEL"},
		{name: "relative base URL", env: map[string]string{"PROVIDER": "openai", "MODEL": "m", "BASE_URL": "ollama/v1"}, problem: "SPESEN_EXTRACT_BASE_URL"},
	} {
		t.Run(c.name, func(t *testing.T) {
			for k, v := range c.env {
				t.Setenv("SPESEN_EXTRACT_"+k, v)
			}
			cfg, err := LoadConfig()
			if c.problem != "" {
				if err == nil || !strings.Contains(err.Error(), c.problem) {
					t.Errorf("error = %v, want %s", err, c.problem)
				}
				return
			}
			if err != nil || (cfg.Extract != nil) != c.on {
				t.Errorf("config %v, %v", cfg.Extract != nil, err)
			}
		})
	}
}
