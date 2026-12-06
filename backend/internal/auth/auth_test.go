package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secret = []byte("test-secret-that-is-at-least-32-characters")

func TestPasswordHashAndCheck(t *testing.T) {
	hash, err := HashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if hash == "correct horse" {
		t.Fatal("the hash must not be the password itself")
	}
	if !CheckPassword(hash, "correct horse") {
		t.Error("the right password was rejected")
	}
	if CheckPassword(hash, "wrong horse") {
		t.Error("a wrong password was accepted")
	}
}

func TestPasswordProblem(t *testing.T) {
	cases := map[string]bool{ // password -> should be OK
		"1234567":               false, // 7 chars: too short
		"12345678":              true,
		strings.Repeat("a", 72): true,
		strings.Repeat("a", 73): false, // bcrypt would ignore the 73rd byte
	}
	for pw, wantOK := range cases {
		if gotOK := PasswordProblem(pw) == ""; gotOK != wantOK {
			t.Errorf("PasswordProblem(len %d): ok=%v, want %v", len(pw), gotOK, wantOK)
		}
	}
}

func TestTokenRoundTrip(t *testing.T) {
	token, err := NewToken(secret, 42, "a@b.com")
	if err != nil {
		t.Fatal(err)
	}
	id, err := ParseToken(secret, token)
	if err != nil || id != 42 {
		t.Fatalf("ParseToken = %d, %v; want 42, nil", id, err)
	}
}

func TestTokenWithWrongSecretIsRejected(t *testing.T) {
	token, _ := NewToken(secret, 42, "a@b.com")
	if _, err := ParseToken([]byte("another-secret-that-is-at-least-32-chars"), token); err == nil {
		t.Fatal("a token signed with another secret was accepted")
	}
}

func TestTamperedTokenIsRejected(t *testing.T) {
	token, _ := NewToken(secret, 42, "a@b.com")
	parts := strings.Split(token, ".")
	// Replace the payload with one claiming to be user 1, keep the old signature.
	fake, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		RegisteredClaims: jwt.RegisteredClaims{Subject: "1", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))},
	}).SignedString([]byte("x"))
	parts[1] = strings.Split(fake, ".")[1]
	if _, err := ParseToken(secret, strings.Join(parts, ".")); err == nil {
		t.Fatal("a token with a changed payload was accepted")
	}
}

func TestUnsignedAlgNoneTokenIsRejected(t *testing.T) {
	token, _ := jwt.NewWithClaims(jwt.SigningMethodNone, Claims{
		RegisteredClaims: jwt.RegisteredClaims{Subject: "1", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))},
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if _, err := ParseToken(secret, token); err == nil {
		t.Fatal(`an "alg: none" token was accepted`)
	}
}

func TestExpiredTokenIsRejected(t *testing.T) {
	token, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		RegisteredClaims: jwt.RegisteredClaims{Subject: "1", ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute))},
	}).SignedString(secret)
	if _, err := ParseToken(secret, token); err == nil {
		t.Fatal("an expired token was accepted")
	}
}
