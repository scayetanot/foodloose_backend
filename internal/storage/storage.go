package storage

import (
	"context"
	"time"
)

// Storage defines the interface for file storage operations
type Storage interface {
	// GeneratePresignedUploadURL generates a presigned URL for uploading a file
	GeneratePresignedUploadURL(ctx context.Context, key string, contentType string, expirationMinutes int) (uploadURL string, fileURL string, err error)

	// GeneratePresignedDownloadURL generates a presigned URL for downloading a file
	GeneratePresignedDownloadURL(ctx context.Context, key string, expirationMinutes int) (string, error)

	// GetPublicURL returns the public URL for a file
	GetPublicURL(key string) string

	// Initialize initializes the storage backend
	Initialize() error

	// Close closes any open connections
	Close() error
}

// UploadToken represents a token for uploading files
type UploadToken struct {
	Token     string    `json:"token"`
	Key       string    `json:"key"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Config holds storage configuration
type Config struct {
	// Storage type: "s3" or "local"
	Type string

	// S3 configuration
	S3Bucket    string
	S3Region    string
	S3AccessKey string
	S3SecretKey string

	// Local storage configuration
	LocalBasePath string // Base directory for local storage
	LocalBaseURL  string // Base URL for accessing files (e.g., http://localhost:8080/uploads)
}

