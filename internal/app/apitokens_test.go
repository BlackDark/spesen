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

	if _, err := a.CreateAPIToken(ctx, owner, APITokenInput{Name: "  "}); code(err) != "token.name_required" {
		t.Fatalf("blank name: %v", err)
	}
	tok := must(a.CreateAPIToken(ctx, owner, APITokenInput{Name: "Claude"}))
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
	otherTok := must(a.CreateAPIToken(ctx, other, APITokenInput{Name: "Agent"}))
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
	if next := must(a.CreateAPIToken(ctx, owner, APITokenInput{Name: "Next"})); next.ID <= otherTok.ID {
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
	for range maxAPITokens {
		must(a.CreateAPIToken(ctx, u, APITokenInput{Name: "t"}))
	}
	if _, err := a.CreateAPIToken(ctx, u, APITokenInput{Name: "one too many"}); code(err) != "token.limit" {
		t.Fatalf("limit: %v", err)
	}
}
