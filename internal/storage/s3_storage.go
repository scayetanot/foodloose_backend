package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// S3Storage implements Storage interface using AWS S3
type S3Storage struct {
	client     *s3.Client
	bucketName string
	region     string
}

// NewS3Storage creates a new S3 storage instance
func NewS3Storage(cfg Config) *S3Storage {
	return &S3Storage{
		bucketName: cfg.S3Bucket,
		region:     cfg.S3Region,
	}
}

// Initialize initializes the S3 client
func (s *S3Storage) Initialize() error {
	// This will be called with proper credentials from config
	return nil
}

// InitializeWithCredentials initializes S3 with explicit credentials
func (s *S3Storage) InitializeWithCredentials(accessKey, secretKey string) error {
	awsConfig, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion(s.region),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			accessKey,
			secretKey,
			"",
		)),
	)
	if err != nil {
		return fmt.Errorf("failed to load AWS config: %w", err)
	}

	s.client = s3.NewFromConfig(awsConfig)
	return nil
}

// GeneratePresignedUploadURL generates a presigned URL for uploading
func (s *S3Storage) GeneratePresignedUploadURL(ctx context.Context, key string, contentType string, expirationMinutes int) (string, string, error) {
	if s.client == nil {
		return "", "", fmt.Errorf("S3 client not initialized")
	}

	presignClient := s3.NewPresignClient(s.client)

	request, err := presignClient.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucketName),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
	}, func(opts *s3.PresignOptions) {
		opts.Expires = time.Duration(expirationMinutes) * time.Minute
	})

	if err != nil {
		return "", "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}

	fileURL := fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", s.bucketName, s.region, key)
	return request.URL, fileURL, nil
}

// GeneratePresignedDownloadURL generates a presigned URL for downloading
func (s *S3Storage) GeneratePresignedDownloadURL(ctx context.Context, key string, expirationMinutes int) (string, error) {
	if s.client == nil {
		return "", fmt.Errorf("S3 client not initialized")
	}

	presignClient := s3.NewPresignClient(s.client)

	request, err := presignClient.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucketName),
		Key:    aws.String(key),
	}, func(opts *s3.PresignOptions) {
		opts.Expires = time.Duration(expirationMinutes) * time.Minute
	})

	if err != nil {
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}

	return request.URL, nil
}

// GetPublicURL returns the public URL for a file
func (s *S3Storage) GetPublicURL(key string) string {
	return fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", s.bucketName, s.region, key)
}

// Close closes the S3 client
func (s *S3Storage) Close() error {
	// S3 client doesn't need explicit closing
	return nil
}
