package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/blackdark/spesen/internal/api"
	"github.com/blackdark/spesen/internal/extract"
	"github.com/blackdark/spesen/internal/folderimport"
	"github.com/blackdark/spesen/internal/storage"
)

// Config is read from SPESEN_* environment variables. Secrets can also be
// read from a file named by the variable with a _FILE suffix.
type Config struct {
	Listen         string
	DataDir        string
	BaseURL        string
	SecureCookies  bool
	SetupToken     string
	PasswordLogin  bool
	OIDC           *api.OIDCConfig
	S3             *storage.S3Config
	Extract        *extract.Config      // nil turns receipt reading off
	Folder         *folderimport.Config // nil turns the folder import off
	Typst          string
	MaxUploadBytes int64
	MaxPixels      int64
	MaxPDFPages    int
	LogLevel       slog.Level
}

func env(name, def string) string {
	if v, ok := os.LookupEnv(name); ok {
		return strings.TrimSpace(v)
	}
	return def
}

func secret(name string) (string, error) {
	if p := env(name+"_FILE", ""); p != "" {
		b, err := os.ReadFile(p)
		if err != nil {
			return "", fmt.Errorf("%s_FILE: %w", name, err)
		}
		return strings.TrimSpace(string(b)), nil
	}
	return env(name, ""), nil
}

func list(name string) []string {
	var out []string
	for _, s := range strings.Split(env(name, ""), ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// LoadConfig reads and validates the configuration; invalid combinations
// fail at startup.
func LoadConfig() (*Config, error) {
	c := &Config{
		Listen:  env("SPESEN_LISTEN", ":8080"),
		DataDir: env("SPESEN_DATA_DIR", "/data"),
		BaseURL: strings.TrimRight(env("SPESEN_BASE_URL", "http://localhost:8080"), "/"),
		Typst:   env("SPESEN_TYPST", "typst"),
	}
	var errs []error
	u, err := url.Parse(c.BaseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		errs = append(errs, errors.New("SPESEN_BASE_URL must be an absolute http(s) URL"))
	} else {
		c.SecureCookies = u.Scheme == "https"
	}
	if c.SetupToken, err = secret("SPESEN_SETUP_TOKEN"); err != nil {
		errs = append(errs, err)
	}
	c.PasswordLogin, err = strconv.ParseBool(env("SPESEN_PASSWORD_LOGIN", "true"))
	if err != nil {
		errs = append(errs, errors.New("SPESEN_PASSWORD_LOGIN must be true or false"))
	}
	if issuer := env("SPESEN_OIDC_ISSUER", ""); issuer != "" {
		o := &api.OIDCConfig{
			Issuer: issuer, ClientID: env("SPESEN_OIDC_CLIENT_ID", ""), Label: env("SPESEN_OIDC_LABEL", "Pocket ID"),
			GroupsClaim: env("SPESEN_OIDC_GROUPS_CLAIM", "groups"), AllowedGroups: list("SPESEN_OIDC_ALLOWED_GROUPS"), AdminGroups: list("SPESEN_OIDC_ADMIN_GROUPS"),
			Scopes: list("SPESEN_OIDC_SCOPES"),
		}
		if o.ClientSecret, err = secret("SPESEN_OIDC_CLIENT_SECRET"); err != nil {
			errs = append(errs, err)
		}
		if o.ClientID == "" {
			errs = append(errs, errors.New("SPESEN_OIDC_CLIENT_ID is required with SPESEN_OIDC_ISSUER"))
		}
		c.OIDC = o
	}
	if c.S3, err = s3Config(); err != nil {
		errs = append(errs, err)
	}
	if c.Extract, err = extractConfig(); err != nil {
		errs = append(errs, err)
	}
	if c.Folder, err = folderConfig(); err != nil {
		errs = append(errs, err)
	}
	if !c.PasswordLogin && c.OIDC == nil {
		errs = append(errs, errors.New("enable at least one login mode (SPESEN_PASSWORD_LOGIN or SPESEN_OIDC_ISSUER)"))
	}
	mb, err := strconv.Atoi(env("SPESEN_MAX_UPLOAD_MB", "25"))
	if err != nil || mb < 1 || mb > 25 {
		errs = append(errs, errors.New("SPESEN_MAX_UPLOAD_MB must be between 1 and 25"))
	}
	c.MaxUploadBytes = int64(mb) << 20
	px, err := strconv.ParseInt(env("SPESEN_MAX_MEGAPIXELS", "40"), 10, 64)
	if err != nil || px < 1 || px > 40 {
		errs = append(errs, errors.New("SPESEN_MAX_MEGAPIXELS must be between 1 and 40"))
	}
	c.MaxPixels = px * 1_000_000
	if c.MaxPDFPages, err = strconv.Atoi(env("SPESEN_MAX_PDF_PAGES", "50")); err != nil || c.MaxPDFPages < 1 || c.MaxPDFPages > 50 {
		errs = append(errs, errors.New("SPESEN_MAX_PDF_PAGES must be between 1 and 50"))
	}
	if err := c.LogLevel.UnmarshalText([]byte(env("SPESEN_LOG_LEVEL", "info"))); err != nil {
		errs = append(errs, errors.New("SPESEN_LOG_LEVEL must be debug, info, warn or error"))
	}
	return c, errors.Join(errs...)
}

// s3Config returns nil when no bucket is configured. Any S3 setting turns the
// bucket on, so a typing error cannot silently fall back to local files.
func s3Config() (*storage.S3Config, error) {
	accessKey, accessErr := secret("SPESEN_S3_ACCESS_KEY_ID")
	secretKey, secretErr := secret("SPESEN_S3_SECRET_ACCESS_KEY")
	if err := errors.Join(accessErr, secretErr); err != nil {
		return nil, err
	}
	c := storage.S3Config{
		Endpoint: env("SPESEN_S3_ENDPOINT", ""), Region: env("SPESEN_S3_REGION", ""), Bucket: env("SPESEN_S3_BUCKET", ""),
		AccessKey: accessKey, SecretKey: secretKey,
	}
	if c == (storage.S3Config{}) {
		return nil, nil
	}
	var errs []error
	u, err := url.Parse(c.Endpoint)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || strings.Trim(u.Path, "/") != "" {
		errs = append(errs, errors.New("SPESEN_S3_ENDPOINT must be an http(s) URL without a path"))
	}
	for _, required := range []struct{ name, value string }{
		{"SPESEN_S3_REGION", c.Region}, {"SPESEN_S3_BUCKET", c.Bucket},
		{"SPESEN_S3_ACCESS_KEY_ID", c.AccessKey}, {"SPESEN_S3_SECRET_ACCESS_KEY", c.SecretKey},
	} {
		if required.value == "" {
			errs = append(errs, fmt.Errorf("%s is required when S3 storage is configured", required.name))
		}
	}
	return &c, errors.Join(errs...)
}

// extractConfig returns nil when no provider is configured. Receipts are only
// sent to a provider the operator names.
func extractConfig() (*extract.Config, error) {
	key, err := secret("SPESEN_EXTRACT_API_KEY")
	if err != nil {
		return nil, err
	}
	c := extract.Config{Provider: env("SPESEN_EXTRACT_PROVIDER", ""), APIKey: key, Model: env("SPESEN_EXTRACT_MODEL", ""), BaseURL: env("SPESEN_EXTRACT_BASE_URL", "")}
	if c == (extract.Config{}) {
		return nil, nil
	}
	var errs []error
	switch c.Provider {
	case "claude", "gemini":
		if c.APIKey == "" {
			errs = append(errs, fmt.Errorf("SPESEN_EXTRACT_API_KEY is required for %s", c.Provider))
		}
	case "openai":
		if c.Model == "" {
			errs = append(errs, errors.New("SPESEN_EXTRACT_MODEL is required for openai"))
		}
	default:
		errs = append(errs, errors.New("SPESEN_EXTRACT_PROVIDER must be claude, gemini or openai"))
	}
	if c.BaseURL != "" {
		if u, err := url.Parse(c.BaseURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			errs = append(errs, errors.New("SPESEN_EXTRACT_BASE_URL must be an absolute http(s) URL"))
		}
	}
	return &c, errors.Join(errs...)
}

// folderConfig returns nil when no folder is watched.
func folderConfig() (*folderimport.Config, error) {
	password, err := secret("SPESEN_WEBDAV_PASSWORD")
	if err != nil {
		return nil, err
	}
	c := folderimport.Config{URL: env("SPESEN_WEBDAV_URL", ""), Username: env("SPESEN_WEBDAV_USERNAME", ""), Password: password, Account: env("SPESEN_WEBDAV_ACCOUNT", "")}
	if c == (folderimport.Config{}) {
		return nil, nil
	}
	var errs []error
	u, err := url.Parse(c.URL)
	switch {
	case err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "":
		errs = append(errs, errors.New("SPESEN_WEBDAV_URL must be an absolute http(s) URL"))
	case u.User != nil:
		errs = append(errs, errors.New("SPESEN_WEBDAV_URL must not contain credentials; use SPESEN_WEBDAV_USERNAME and SPESEN_WEBDAV_PASSWORD"))
	}
	if c.Account == "" {
		errs = append(errs, errors.New("SPESEN_WEBDAV_ACCOUNT is required: the username or OIDC subject that receives the receipts"))
	}
	if c.Interval, err = time.ParseDuration(env("SPESEN_WEBDAV_INTERVAL", "5m")); err != nil || c.Interval < 10*time.Second {
		errs = append(errs, errors.New("SPESEN_WEBDAV_INTERVAL must be a duration of at least 10s, e.g. 5m"))
	}
	return &c, errors.Join(errs...)
}

func randomToken() string {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}
