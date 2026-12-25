package app

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestChangePasswordEndsTheOtherSessions(t *testing.T) {
	a := newTestApp(t)
	ctx := context.Background()
	owner := newUser(t, a)
	u := must(a.CreateUser(ctx, owner, "user-b", "User B", "correct horse battery", false))
	current := must(a.CreateSession(ctx, u.ID, "password"))
	other := must(a.CreateSession(ctx, u.ID, "password"))
	foreign := must(a.CreateSession(ctx, owner.ID, "password"))

	if err := a.ChangePassword(ctx, u, current, "not the password", "a new long password"); code(err) != "password.wrong" {
		t.Fatalf("wrong password: %v", err)
	}
	must(a.SessionUser(ctx, other))

	if err := a.ChangePassword(ctx, u, current, "correct horse battery", "a new long password"); err != nil {
		t.Fatal(err)
	}
	must(a.SessionUser(ctx, current))
	must(a.SessionUser(ctx, foreign))
	if _, err := a.SessionUser(ctx, other); err != ErrUnauthorized {
		t.Fatalf("other session after the change: %v", err)
	}
}

func TestChangePasswordNeedsALiveSession(t *testing.T) {
	a := newTestApp(t)
	ctx := context.Background()
	u := newUser(t, a)
	session := must(a.CreateSession(ctx, u.ID, "password"))
	if err := a.EndSession(ctx, session); err != nil {
		t.Fatal(err)
	}
	if err := a.ChangePassword(ctx, u, session, "correct horse battery", "a new long password"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("change with an ended session: %v", err)
	}
	if _, _, err := a.PasswordLogin(ctx, u.Username, "correct horse battery", "test"); err != nil {
		t.Fatalf("the password changed anyway: %v", err)
	}
}

func TestLoginOverlappingAPasswordChangeGetsNoSession(t *testing.T) {
	a := newTestApp(t)
	ctx := context.Background()
	u := newUser(t, a)
	session := must(a.CreateSession(ctx, u.ID, "password"))
	clock, reads := a.now, 0
	a.now = func() time.Time {
		if reads++; reads == 2 { // the login has checked the password and starts the session
			if err := a.ChangePassword(ctx, u, session, "correct horse battery", "a new long password"); err != nil {
				t.Fatal(err)
			}
		}
		return clock()
	}
	if _, _, err := a.PasswordLogin(ctx, u.Username, "correct horse battery", "test"); code(err) != "login.invalid" {
		t.Fatalf("login with the replaced password: %v", err)
	}
	if sessionCount(t, a) != 1 {
		t.Fatalf("want only the session that changed the password")
	}
}

func TestChangePasswordNeedsAnUnexpiredSession(t *testing.T) {
	a := newTestApp(t)
	ctx := context.Background()
	u := newUser(t, a)
	session := must(a.CreateSession(ctx, u.ID, "password"))
	other := must(a.CreateSession(ctx, u.ID, "password"))
	if _, err := a.DB.Exec(`UPDATE sessions SET expires_at = '2000-01-01T00:00:00Z' WHERE token_hash = ?`, tokenHash(session)); err != nil {
		t.Fatal(err)
	}
	if err := a.ChangePassword(ctx, u, session, "correct horse battery", "a new long password"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("change with an expired session: %v", err)
	}
	must(a.SessionUser(ctx, other))
}

func TestDeactivationDuringALoginLeavesNoSession(t *testing.T) {
	a := newTestApp(t)
	ctx := context.Background()
	owner := newUser(t, a)
	u := must(a.CreateUser(ctx, owner, "user-b", "User B", "correct horse battery", false))
	before := sessionCount(t, a)
	clock, reads := a.now, 0
	a.now = func() time.Time {
		if reads++; reads == 2 { // the login has checked the password and starts the session
			if err := a.SetActive(ctx, owner, u.ID, false, "left"); err != nil {
				t.Fatal(err)
			}
		}
		return clock()
	}
	if _, _, err := a.PasswordLogin(ctx, u.Username, "correct horse battery", "test"); code(err) != "login.invalid" {
		t.Fatalf("login of a deactivated user: %v", err)
	}
	if n := sessionCount(t, a); n != before {
		t.Fatalf("the login left %d session(s)", n-before)
	}
}

func TestLinkingAnIdentityNeedsALiveSession(t *testing.T) {
	a := newTestApp(t)
	ctx := context.Background()
	u := newUser(t, a)
	session := must(a.CreateSession(ctx, u.ID, "password"))
	id := OIDCIdentity{Issuer: "https://id.example.com", Subject: "s1"}
	if err := a.EndSession(ctx, session); err != nil {
		t.Fatal(err)
	}
	if err := a.LinkOIDC(ctx, u, session, id); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("link with an ended session: %v", err)
	}
	if err := a.LinkOIDC(ctx, u, must(a.CreateSession(ctx, u.ID, "password")), id); err != nil {
		t.Fatal(err)
	}
}

func sessionCount(t *testing.T, a *App) (n int) {
	t.Helper()
	if err := a.DB.QueryRow(`SELECT count(*) FROM sessions`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
