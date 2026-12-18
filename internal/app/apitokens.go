package app

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"strings"
	"time"
)

// APITokenPrefix marks Spesen API tokens, so secret scanners and people
// recognize a leaked one.
const APITokenPrefix = "spesen_"

// maxAPITokens bounds the tokens of one user; one per agent or device is
// plenty.
const maxAPITokens = 20

// apiTokenUseInterval limits how often a token's last use is written, so
// every agent request does not become a database write.
const apiTokenUseInterval = time.Minute

// APIToken is a personal access token for agents (MCP). The secret itself
// is shown once on creation and stored only as a SHA-256 hash.
type APIToken struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	CreatedAt  string `json:"createdAt"`
	LastUsedAt string `json:"lastUsedAt,omitempty"`
}

// NewAPIToken is a created token with its secret.
type NewAPIToken struct {
	APIToken
	Token string `json:"token" doc:"shown only once"`
}

// APITokenInput names a new token.
type APITokenInput struct {
	Name string `json:"name" minLength:"1" maxLength:"100"`
}

// ListAPITokens lists the user's tokens without their secrets.
func (a *App) ListAPITokens(ctx context.Context, u *User) ([]APIToken, error) {
	return queryAll(ctx, a.DB, func(rows *sql.Rows) (t APIToken, err error) {
		var used sql.NullString
		err = rows.Scan(&t.ID, &t.Name, &t.CreatedAt, &used)
		t.LastUsedAt = used.String
		return t, err
	}, `SELECT id, name, created_at, last_used_at FROM api_tokens WHERE user_id = ? ORDER BY id`, u.ID)
}

// CreateAPIToken creates a token for the user and returns its secret once.
// session is the browser session that asks for it: the insert checks that it
// still exists, so a token cannot outlive a logout or deactivation that
// happened while the request was in flight.
func (a *App) CreateAPIToken(ctx context.Context, u *User, session string, in APITokenInput) (*NewAPIToken, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, Invalid("token.name_required", "a name is required")
	}
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return nil, err
	}
	t := &NewAPIToken{APIToken: APIToken{Name: name}, Token: APITokenPrefix + base64.RawURLEncoding.EncodeToString(secret)}
	err := a.tx(ctx, func(tx *sql.Tx) error {
		// Sampled under the write lock, so a session that expired while the
		// request waited for it no longer counts.
		t.CreatedAt = a.stamp()
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM api_tokens WHERE user_id = ?`, u.ID).Scan(&n); err != nil {
			return err
		}
		if n >= maxAPITokens {
			return Invalid("token.limit", "too many tokens; delete one first")
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO api_tokens(user_id, name, token_hash, created_at)
			SELECT ?, ?, ?, ? WHERE EXISTS (SELECT 1 FROM sessions WHERE token_hash = ? AND user_id = ? AND expires_at > ?)`,
			u.ID, name, tokenHash(t.Token), t.CreatedAt, tokenHash(session), u.ID, t.CreatedAt)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrUnauthorized
		}
		if t.ID, err = res.LastInsertId(); err != nil {
			return err
		}
		return a.audit(ctx, tx, u.ID, u.ID, "api_token", t.ID, "create", "", map[string]any{"name": name})
	})
	if err != nil {
		return nil, err
	}
	return t, nil
}

// DeleteAPIToken revokes one of the user's tokens immediately.
func (a *App) DeleteAPIToken(ctx context.Context, u *User, id int64) error {
	return a.tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM api_tokens WHERE id = ? AND user_id = ?`, id, u.ID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		return a.audit(ctx, tx, u.ID, u.ID, "api_token", id, "delete", "", nil)
	})
}

// APITokenUser resolves a token to its active user and records its use.
func (a *App) APITokenUser(ctx context.Context, token string) (*User, error) {
	if !strings.HasPrefix(token, APITokenPrefix) {
		return nil, ErrUnauthorized
	}
	hash := tokenHash(token)
	u, err := scanUser(a.DB.QueryRowContext(ctx, `SELECT `+userCols+` FROM api_tokens t JOIN users u ON u.id = t.user_id WHERE t.token_hash = ? AND u.active = 1`, hash))
	if err != nil {
		return nil, ErrUnauthorized
	}
	now := a.now().UTC()
	_, err = a.DB.ExecContext(ctx, `UPDATE api_tokens SET last_used_at = ? WHERE token_hash = ? AND (last_used_at IS NULL OR last_used_at < ?)`,
		now.Format(time.RFC3339), hash, now.Add(-apiTokenUseInterval).Format(time.RFC3339))
	return u, err
}

// RevokeAllAPITokens deletes every token and every browser session of every
// user. Operators run it offline after a restore or a downgrade, when the
// database may hold tokens revoked later, or sessions ended later that could
// create new tokens; users then sign in and create new ones.
func (a *App) RevokeAllAPITokens(ctx context.Context) (int64, error) {
	var n int64
	err := a.tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM api_tokens`)
		if err != nil {
			return err
		}
		if n, err = res.RowsAffected(); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM sessions`)
		return err
	})
	return n, err
}
