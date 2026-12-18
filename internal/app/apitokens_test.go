package app

import (
	"context"
	"strings"
	"testing"
)

// TestAPITokens covers the lifecycle of an agent token: shown once, stored
// as a hash, bound to its owner, ended by deletion and deactivation.
func TestAPITokens(t *testing.T) {
	a := newTestApp(t)
	ctx := context.Background()
	owner := newUser(t, a)
	other := must(a.CreateUser(ctx, owner, "user-b", "User B", "correct horse battery", false))
	session := must(a.CreateSession(ctx, owner.ID, "password"))

	if _, err := a.CreateAPIToken(ctx, owner, session, APITokenInput{Name: "  "}); code(err) != "token.name_required" {
		t.Fatalf("blank name: %v", err)
	}
	tok := must(a.CreateAPIToken(ctx, owner, session, APITokenInput{Name: "Claude"}))
	if !strings.HasPrefix(tok.Token, APITokenPrefix) || len(tok.Token) < 40 {
		t.Fatalf("token %q", tok.Token)
	}
	var stored int
	if err := a.DB.QueryRow(`SELECT count(*) FROM api_tokens WHERE token_hash = ?`, tok.Token).Scan(&stored); err != nil || stored != 0 {
		t.Fatalf("secret stored in plain text: %d, %v", stored, err)
	}

	u := must(a.APITokenUser(ctx, tok.Token))
	if u.ID != owner.ID {
		t.Fatalf("token resolves to user %d, want %d", u.ID, owner.ID)
	}
	list := must(a.ListAPITokens(ctx, owner))
	if len(list) != 1 || list[0].Name != "Claude" || list[0].LastUsedAt == "" {
		t.Fatalf("list = %+v", list)
	}
	if got := must(a.ListAPITokens(ctx, other)); len(got) != 0 {
		t.Fatalf("other user sees %d tokens", len(got))
	}
	for _, bad := range []string{"", "spesen_unknown", strings.TrimPrefix(tok.Token, APITokenPrefix)} {
		if _, err := a.APITokenUser(ctx, bad); err != ErrUnauthorized {
			t.Errorf("token %q: %v", bad, err)
		}
	}
	if err := a.DeleteAPIToken(ctx, other, tok.ID); err != ErrNotFound {
		t.Fatalf("foreign delete: %v", err)
	}

	if err := a.SetActive(ctx, owner, other.ID, true, ""); err != nil {
		t.Fatal(err)
	}
	otherTok := must(a.CreateAPIToken(ctx, other, must(a.CreateSession(ctx, other.ID, "password")), APITokenInput{Name: "Agent"}))
	if err := a.SetActive(ctx, owner, other.ID, false, "left"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.APITokenUser(ctx, otherTok.Token); err != ErrUnauthorized {
		t.Errorf("token of a deactivated user: %v", err)
	}
	if err := a.SetActive(ctx, owner, other.ID, true, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := a.APITokenUser(ctx, otherTok.Token); err != ErrUnauthorized {
		t.Errorf("token after reactivation: %v", err)
	}

	if err := a.DeleteAPIToken(ctx, owner, tok.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := a.APITokenUser(ctx, tok.Token); err != ErrUnauthorized {
		t.Errorf("deleted token: %v", err)
	}
	if next := must(a.CreateAPIToken(ctx, owner, session, APITokenInput{Name: "Next"})); next.ID <= otherTok.ID {
		t.Errorf("token ID %d reused (latest was %d)", next.ID, otherTok.ID)
	}
	var audits int
	if err := a.DB.QueryRow(`SELECT count(*) FROM audit_log WHERE entity = 'api_token' AND entity_id = ?`, tok.ID).Scan(&audits); err != nil || audits != 2 {
		t.Errorf("audit events = %d, %v; want create and delete", audits, err)
	}
}

// TestAPITokenLimit bounds the tokens of one user.
func TestAPITokenLimit(t *testing.T) {
	a := newTestApp(t)
	ctx := context.Background()
	u := newUser(t, a)
	session := must(a.CreateSession(ctx, u.ID, "password"))
	for range maxAPITokens {
		must(a.CreateAPIToken(ctx, u, session, APITokenInput{Name: "t"}))
	}
	if _, err := a.CreateAPIToken(ctx, u, session, APITokenInput{Name: "one too many"}); code(err) != "token.limit" {
		t.Fatalf("limit: %v", err)
	}
}

// TestAPITokenNeedsLiveSession: a request admitted before a deactivation (or
// a logout) cannot leave a token behind once its session is gone, even if
// the user is reactivated before the insert.
func TestAPITokenNeedsLiveSession(t *testing.T) {
	a := newTestApp(t)
	ctx := context.Background()
	owner := newUser(t, a)
	other := must(a.CreateUser(ctx, owner, "user-b", "User B", "correct horse battery", false))
	session := must(a.CreateSession(ctx, other.ID, "password"))

	if _, err := a.CreateAPIToken(ctx, other, must(a.CreateSession(ctx, owner.ID, "password")), APITokenInput{Name: "foreign"}); err != ErrUnauthorized {
		t.Fatalf("another user's session: %v", err)
	}
	if err := a.SetActive(ctx, owner, other.ID, false, "left"); err != nil {
		t.Fatal(err)
	}
	if err := a.SetActive(ctx, owner, other.ID, true, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := a.CreateAPIToken(ctx, other, session, APITokenInput{Name: "late"}); err != ErrUnauthorized {
		t.Fatalf("ended session: %v", err)
	}
	if n := len(must(a.ListAPITokens(ctx, other))); n != 0 {
		t.Fatalf("%d tokens left behind", n)
	}
	must(a.CreateAPIToken(ctx, other, must(a.CreateSession(ctx, other.ID, "password")), APITokenInput{Name: "fresh"}))

	if n := must(a.RevokeAllAPITokens(ctx)); n != 1 {
		t.Fatalf("revoked %d, want 1", n)
	}
	if n := len(must(a.ListAPITokens(ctx, other))); n != 0 {
		t.Fatalf("%d tokens after revoking all", n)
	}
	var sessions int
	if err := a.DB.QueryRow(`SELECT count(*) FROM sessions`).Scan(&sessions); err != nil || sessions != 0 {
		t.Fatalf("%d sessions after revoking all, %v", sessions, err)
	}
}
