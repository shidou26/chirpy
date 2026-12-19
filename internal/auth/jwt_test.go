package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestJWTValid(t *testing.T) {
	tokenSecret := "a-string-secret-at-least-256-bits-long"

	newID := uuid.New()
	token, err := MakeJWT(newID, tokenSecret, time.Minute)
	if err != nil {
		t.Fatalf("error: %v", err)
	}

	validatedID, err := ValidateJWT(token, tokenSecret)
	if err != nil {
		t.Fatalf("error: %v", err)
	}

	if validatedID != newID {
		t.Errorf("error: mismatch between %v and %v", newID, validatedID)
	}
}

func TestJWTExpired(t *testing.T) {
	tokenSecret := "a-string-secret-at-least-256-bits-long"

	newID := uuid.New()
	token, err := MakeJWT(newID, tokenSecret, -time.Hour)
	if err != nil {
		t.Fatalf("error: %v", err)
	}

	_, err = ValidateJWT(token, tokenSecret)
	if err == nil {
		t.Errorf("error: expired token but still recognized")
	}
}

func TestJWTWrong(t *testing.T) {
	tokenSecret := "a-string-secret-at-least-256-bits-long"
	anotherTokenSecret := "a-string-secret-at-least-64-bits-long"

	newID := uuid.New()
	token, err := MakeJWT(newID, tokenSecret, time.Minute)
	if err != nil {
		t.Fatalf("error: %v", err)
	}

	_, err = ValidateJWT(token, anotherTokenSecret)
	if err == nil {
		t.Errorf("error: wrong secret but still recognized")
	}
}