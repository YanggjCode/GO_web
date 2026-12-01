package services

import (
	"testing"

	"demo-go-rebuild/internal/database"
)

func TestAuthServiceLogin(t *testing.T) {
	store, err := database.Connect(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	auth := NewAuthService(store)

	if _, _, err := auth.Login("demo", "wrong"); err != ErrBadLogin {
		t.Fatalf("bad password error = %v", err)
	}
	if _, _, err := auth.Login("nobody", "123456"); err != ErrBadLogin {
		t.Fatalf("missing user error = %v", err)
	}

	token, user, err := auth.Login("demo", "123456")
	if err != nil {
		t.Fatal(err)
	}
	if token == "" || user.Username != "demo" || user.ID == 0 {
		t.Fatalf("login = %s %+v", token, user)
	}

	got, ok := auth.Lookup(token)
	if !ok || got.Username != "demo" || got.ID != user.ID {
		t.Fatalf("lookup = %+v %v", got, ok)
	}
	if _, ok := auth.Lookup("nope"); ok {
		t.Fatal("unknown token should fail")
	}

	otherToken, other, err := auth.Login("other", "123456")
	if err != nil {
		t.Fatal(err)
	}
	if other.Username != "other" || other.ID == user.ID || otherToken == token {
		t.Fatalf("other login = %s %+v", otherToken, other)
	}
}
