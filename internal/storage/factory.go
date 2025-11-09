package storage

import (
	"fmt"
	"log"
)

var globalStorage Storage

// NewStorage creates a new storage instance based on configuration
func NewStorage(cfg Config) (Storage, error) {
	switch cfg.Type {
	case "s3":
		s3Storage := NewS3Storage(cfg)
		if err := s3Storage.InitializeWithCredentials(cfg.S3AccessKey, cfg.S3SecretKey); err != nil {
			return nil, fmt.Errorf("failed to initialize S3 storage: %w", err)
		}
		return s3Storage, nil
	case "local":
		localStorage := NewLocalStorage(cfg)
		if err := localStorage.Initialize(); err != nil {
			return nil, fmt.Errorf("failed to initialize local storage: %w", err)
		}
		return localStorage, nil
	default:
		return nil, fmt.Errorf("unsupported storage type: %s", cfg.Type)
	}
}

// InitializeGlobalStorage initializes the global storage instance
func InitializeGlobalStorage(cfg Config) error {
	storage, err := NewStorage(cfg)
	if err != nil {
		return err
	}
	globalStorage = storage
	log.Printf("Initialized %s storage successfully", cfg.Type)
	return nil
}

// GetGlobalStorage returns the global storage instance
func GetGlobalStorage() Storage {
	return globalStorage
}

// CloseGlobalStorage closes the global storage instance
func CloseGlobalStorage() error {
	if globalStorage != nil {
		return globalStorage.Close()
	}
	return nil
}

