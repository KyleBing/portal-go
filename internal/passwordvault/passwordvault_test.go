package passwordvault

import "testing"

func TestEncryptDecryptRoundTrip(t *testing.T) {
	t.Setenv("PASSWORD_VAULT_SECRET", "test-secret")

	enc, err := encrypt("p@ss 密码 🔑", 1)
	if err != nil {
		t.Fatal(err)
	}
	if enc == "" || enc == "p@ss 密码 🔑" {
		t.Fatalf("unexpected cipher text: %q", enc)
	}
	plain, err := decrypt(enc, 1)
	if err != nil {
		t.Fatal(err)
	}
	if plain != "p@ss 密码 🔑" {
		t.Fatalf("got %q", plain)
	}
}

func TestDecryptRejectsOtherUser(t *testing.T) {
	t.Setenv("PASSWORD_VAULT_SECRET", "test-secret")

	enc, err := encrypt("secret", 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decrypt(enc, 2); err == nil {
		t.Fatal("expected decrypt to fail for another uid")
	}
}

func TestDecryptRejectsChangedKey(t *testing.T) {
	t.Setenv("PASSWORD_VAULT_SECRET", "old-secret")
	enc, err := encrypt("secret", 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PASSWORD_VAULT_SECRET", "new-secret")
	if _, err := decrypt(enc, 1); err == nil {
		t.Fatal("expected decrypt to fail after key change")
	}
}

func TestFallbackToJWTSecret(t *testing.T) {
	t.Setenv("PASSWORD_VAULT_SECRET", "")
	t.Setenv("JWT_SECRET", "jwt-secret")
	if _, err := encrypt("secret", 1); err != nil {
		t.Fatal(err)
	}
	t.Setenv("JWT_SECRET", "")
	if _, err := encrypt("secret", 1); err == nil {
		t.Fatal("expected error when no secret configured")
	}
}

func TestEmptyPasswordStaysEmpty(t *testing.T) {
	t.Setenv("PASSWORD_VAULT_SECRET", "test-secret")
	enc, err := encrypt("", 1)
	if err != nil || enc != "" {
		t.Fatalf("enc=%q err=%v", enc, err)
	}
}
