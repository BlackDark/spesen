package app

import (
	"context"
	"testing"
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
