package services

import "testing"

func TestAuthServiceLogin(t *testing.T) {
	auth := NewAuthService()

	if _, err := auth.Login("demo", "wrong"); err != ErrBadLogin {
		t.Fatalf("bad password error = %v", err)
	}

	token, err := auth.Login("demo", "123456")
	if err != nil {
		t.Fatal(err)
	}
	if token == "" {
		t.Fatal("empty token")
	}

	username, ok := auth.Lookup(token)
	if !ok || username != "demo" {
		t.Fatalf("lookup = %s %v", username, ok)
	}
	if _, ok := auth.Lookup("nope"); ok {
		t.Fatal("unknown token should fail")
	}
}
