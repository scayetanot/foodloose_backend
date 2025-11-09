package utils

import (
	"os"
	"testing"
	"time"
)

func TestGenerateJWT(t *testing.T) {
	// Set up test environment
	os.Setenv("JWT_SECRET", "test-secret-key")
	defer os.Unsetenv("JWT_SECRET")

	userID := int64(123)
	firebaseUID := "firebase-uid-123"
	email := "test@example.com"

	token, err := GenerateJWT(userID, firebaseUID, email)
	if err != nil {
		t.Fatalf("Failed to generate JWT: %v", err)
	}

	if token == "" {
		t.Fatal("Generated token is empty")
	}
}

func TestVerifyJWT(t *testing.T) {
	// Set up test environment
	os.Setenv("JWT_SECRET", "test-secret-key")
	defer os.Unsetenv("JWT_SECRET")

	userID := int64(123)
	firebaseUID := "firebase-uid-123"
	email := "test@example.com"

	// Generate a token
	token, err := GenerateJWT(userID, firebaseUID, email)
	if err != nil {
		t.Fatalf("Failed to generate JWT: %v", err)
	}

	// Verify the token
	claims, err := VerifyJWT(token)
	if err != nil {
		t.Fatalf("Failed to verify JWT: %v", err)
	}

	// Check claims
	if claims.UserID != userID {
		t.Errorf("Expected UserID %d, got %d", userID, claims.UserID)
	}

	if claims.FirebaseUID != firebaseUID {
		t.Errorf("Expected FirebaseUID %s, got %s", firebaseUID, claims.FirebaseUID)
	}

	if claims.Email != email {
		t.Errorf("Expected Email %s, got %s", email, claims.Email)
	}

	// Check expiration
	if claims.ExpiresAt.Time.Before(time.Now()) {
		t.Error("Token should not be expired")
	}
}

func TestVerifyJWT_InvalidToken(t *testing.T) {
	// Set up test environment
	os.Setenv("JWT_SECRET", "test-secret-key")
	defer os.Unsetenv("JWT_SECRET")

	invalidToken := "invalid.token.here"

	_, err := VerifyJWT(invalidToken)
	if err == nil {
		t.Error("Expected error for invalid token, got nil")
	}
}

func TestVerifyJWT_WrongSecret(t *testing.T) {
	userID := int64(123)
	firebaseUID := "firebase-uid-123"
	email := "test@example.com"

	// Generate token with one secret
	os.Setenv("JWT_SECRET", "test-secret-key")
	token, err := GenerateJWT(userID, firebaseUID, email)
	if err != nil {
		t.Fatalf("Failed to generate JWT: %v", err)
	}

	// Try to verify with different secret
	os.Setenv("JWT_SECRET", "wrong-secret-key")
	defer os.Unsetenv("JWT_SECRET")

	_, err = VerifyJWT(token)
	if err == nil {
		t.Error("Expected error when verifying with wrong secret, got nil")
	}
}

func TestGenerateJWT_NoSecret(t *testing.T) {
	// Ensure JWT_SECRET is not set
	os.Unsetenv("JWT_SECRET")

	userID := int64(123)
	firebaseUID := "firebase-uid-123"
	email := "test@example.com"

	_, err := GenerateJWT(userID, firebaseUID, email)
	if err == nil {
		t.Error("Expected error when JWT_SECRET is not set, got nil")
	}
}
