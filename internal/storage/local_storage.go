package storage

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// LocalStorage implements Storage interface using local filesystem
type LocalStorage struct {
	basePath string
	baseURL  string
	tokens   map[string]*UploadToken
	mu       sync.RWMutex
}

// NewLocalStorage creates a new local storage instance
func NewLocalStorage(cfg Config) *LocalStorage {
	return &LocalStorage{
		basePath: cfg.LocalBasePath,
		baseURL:  cfg.LocalBaseURL,
		tokens:   make(map[string]*UploadToken),
	}
}

// Initialize creates the base directory if it doesn't exist
func (l *LocalStorage) Initialize() error {
	if l.basePath == "" {
		l.basePath = "./uploads"
	}
	if l.baseURL == "" {
		l.baseURL = "http://localhost:8080/uploads"
	}

	// Create base directory
	if err := os.MkdirAll(l.basePath, 0755); err != nil {
		return fmt.Errorf("failed to create uploads directory: %w", err)
	}

	// Start cleanup goroutine for expired tokens
	go l.cleanupExpiredTokens()

	return nil
}

// GeneratePresignedUploadURL generates a token for uploading
func (l *LocalStorage) GeneratePresignedUploadURL(ctx context.Context, key string, contentType string, expirationMinutes int) (string, string, error) {
	// Generate a random token
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", "", fmt.Errorf("failed to generate token: %w", err)
	}
	token := base64.URLEncoding.EncodeToString(tokenBytes)

	expiresAt := time.Now().Add(time.Duration(expirationMinutes) * time.Minute)

	uploadToken := &UploadToken{
		Token:     token,
		Key:       key,
		ExpiresAt: expiresAt,
	}

	l.mu.Lock()
	l.tokens[token] = uploadToken
	l.mu.Unlock()

	// Create directory for the file
	dir := filepath.Dir(filepath.Join(l.basePath, key))
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", "", fmt.Errorf("failed to create directory: %w", err)
	}

	// Upload URL includes the token
	uploadURL := fmt.Sprintf("%s/upload?token=%s", l.baseURL, token)
	fileURL := fmt.Sprintf("%s/%s", l.baseURL, key)

	return uploadURL, fileURL, nil
}

// GeneratePresignedDownloadURL generates a URL for downloading (same as public URL for local storage)
func (l *LocalStorage) GeneratePresignedDownloadURL(ctx context.Context, key string, expirationMinutes int) (string, error) {
	return l.GetPublicURL(key), nil
}

// GetPublicURL returns the public URL for a file
func (l *LocalStorage) GetPublicURL(key string) string {
	return fmt.Sprintf("%s/%s", l.baseURL, key)
}

// ValidateToken validates an upload token and returns the associated key
func (l *LocalStorage) ValidateToken(token string) (string, error) {
	l.mu.RLock()
	uploadToken, exists := l.tokens[token]
	l.mu.RUnlock()

	if !exists {
		return "", fmt.Errorf("invalid token")
	}

	if time.Now().After(uploadToken.ExpiresAt) {
		l.mu.Lock()
		delete(l.tokens, token)
		l.mu.Unlock()
		return "", fmt.Errorf("token expired")
	}

	return uploadToken.Key, nil
}

// SaveFile saves an uploaded file to the local filesystem
func (l *LocalStorage) SaveFile(key string, data []byte) error {
	filePath := filepath.Join(l.basePath, key)

	// Ensure directory exists
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Write file
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// GetFilePath returns the absolute file path for a key
func (l *LocalStorage) GetFilePath(key string) string {
	return filepath.Join(l.basePath, key)
}

// cleanupExpiredTokens periodically removes expired tokens
func (l *LocalStorage) cleanupExpiredTokens() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		l.mu.Lock()
		now := time.Now()
		for token, uploadToken := range l.tokens {
			if now.After(uploadToken.ExpiresAt) {
				delete(l.tokens, token)
			}
		}
		l.mu.Unlock()
	}
}

// Close cleans up resources
func (l *LocalStorage) Close() error {
	// Nothing to close for local storage
	return nil
}

