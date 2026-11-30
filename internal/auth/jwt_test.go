package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMakeAndValidateJWT(t *testing.T) {
	userID := uuid.New()
	secret := "super-secret-key"

	tokenStr, err := MakeJWT(userID, secret, time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT failed: %v", err)
	}
	if tokenStr == "" {
		t.Fatal("expected non-empty token string")
	}

	parsedID, err := ValidateJWT(tokenStr, secret)
	if err != nil {
		t.Fatalf("ValidateJWT failed: %v", err)
	}
	if parsedID != userID {
		t.Errorf("expected userID %v, got %v", userID, parsedID)
	}
}

func TestValidateJWTExpired(t *testing.T) {
	userID := uuid.New()
	secret := "super-secret-key"

	tokenStr, err := MakeJWT(userID, secret, -time.Minute)
	if err != nil {
		t.Fatalf("MakeJWT failed: %v", err)
	}

	_, err = ValidateJWT(tokenStr, secret)
	if err == nil {
		t.Fatal("expected error for expired JWT, got nil")
	}
}

func TestValidateJWTWrongSecret(t *testing.T) {
	userID := uuid.New()
	rightSecret := "right-secret-key"
	wrongSecret := "wrong-secret-key"

	tokenStr, err := MakeJWT(userID, rightSecret, time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT failed: %v", err)
	}

	_, err = ValidateJWT(tokenStr, wrongSecret)
	if err == nil {
		t.Fatal("expected error for JWT signed with wrong secret, got nil")
	}
}

func TestValidateJWTMalformed(t *testing.T) {
	_, err := ValidateJWT("not.a.valid.jwt", "super-secret-key")
	if err == nil {
		t.Fatal("expected error for malformed JWT, got nil")
	}
}
