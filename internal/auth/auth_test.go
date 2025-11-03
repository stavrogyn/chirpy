package auth

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func TestHashPassword(t *testing.T) {
	password := "password"
	hash, err := HashPassword(password)
	if err != nil {
		t.Errorf(`HashPassword(%q) = %v, want nil`, password, err)
	}
	if hash == "" {
		t.Errorf(`HashPassword(%q) = %q, want non-empty string`, password, hash)
	}
}

func TestCheckPasswordHash(t *testing.T) {
	password := "password"
	hash, err := HashPassword(password)
	if err != nil {
		t.Errorf(`HashPassword(%q) = %v, want nil`, password, err)
	}
	valid, err := CheckPasswordHash(password, hash)
	if err != nil {
		t.Errorf(`CheckPasswordHash(%q, %q) = %v, want nil`, password, hash, err)
	}
	if !valid {
		t.Errorf(`CheckPasswordHash(%q, %q) = %v, want true`, password, hash, valid)
	}
}

func TestValidateValidJWT(t *testing.T) {
	userID := uuid.New()
	tokenSecret := "token"
	token, err := MakeJWT(userID, tokenSecret)
	if err != nil {
		t.Errorf(`MakeJWT(%v, %q) = %v, want nil`, userID, tokenSecret, err)
	}
	if token == "" {
		t.Errorf(`MakeJWT(%v, %q) = %q, want non-empty string`, userID, tokenSecret, token)
	}
	validUserID, err := ValidateJWT(token, tokenSecret)
	if err != nil {
		t.Errorf(`ValidateJWT(%q, %q) = %v, want nil`, token, tokenSecret, err)
	}
	if validUserID != userID {
		t.Errorf(`ValidateJWT(%q, %q) = %v, want %v`, token, tokenSecret, userID, userID)
	}
}

func TestValidateInvalidJWT(t *testing.T) {
	token := "invalid"
	tokenSecret := "token"
	_, err := ValidateJWT(token, tokenSecret)
	if err == nil {
		t.Errorf(`ValidateJWT(%q, %q) = %v, want nil`, token, tokenSecret, err)
	}
}

func TestExpiredJWT(t *testing.T) {
	userID := uuid.New()
	tokenSecret := "token"
	token, err := MakeJWT(userID, tokenSecret)
	if err != nil {
		t.Errorf(`MakeJWT(%v, %q) = %v, want nil`, userID, tokenSecret, err)
	}
	if token == "" {
		t.Errorf(`MakeJWT(%v, %q) = %q, want non-empty string`, userID, tokenSecret, token)
	}
}

func TestGetBearerTokenValidToken(t *testing.T) {
	headers := http.Header{
		"Authorization": []string{"Bearer BIASLar5ctUZWz5NEA2O4rVw5dWXWQl"},
	}
	token, err := GetBearerToken(headers)

	if err != nil {
		t.Errorf(`GetBearerToken(%v) = %v, want nil`, headers, err)
	}
	if token != "BIASLar5ctUZWz5NEA2O4rVw5dWXWQl" {
		t.Errorf(`GetBearerToken(%v) = %q, want %q`, headers, token, "BIASLar5ctUZWz5NEA2O4rVw5dWXWQl")
	}
}
