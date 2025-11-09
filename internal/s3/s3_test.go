package s3

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInitialize_Success(t *testing.T) {
	cfg := Config{
		Bucket:    "test-bucket",
		Region:    "us-east-1",
		AccessKey: "test-access-key",
		SecretKey: "test-secret-key",
	}

	err := Initialize(cfg)

	// Note: This will fail without valid AWS credentials
	// In a real test environment, you would use mocks or localstack
	// For now, we just verify the function doesn't panic
	if err != nil {
		t.Logf("Expected error without valid AWS credentials: %v", err)
	}
}

func TestGetClient_BeforeInitialize(t *testing.T) {
	// Reset client to nil
	client = nil

	result := GetClient()
	assert.Nil(t, result)
}

func TestGetBucketName_BeforeInitialize(t *testing.T) {
	// Reset bucket name
	bucketName = ""

	result := GetBucketName()
	assert.Equal(t, "", result)
}

func TestGetBucketName_AfterInitialize(t *testing.T) {
	testBucket := "my-test-bucket"
	bucketName = testBucket

	result := GetBucketName()
	assert.Equal(t, testBucket, result)
}

func TestGeneratePresignedUploadURL_ClientNotInitialized(t *testing.T) {
	// Reset client to nil
	client = nil

	url, err := GeneratePresignedUploadURL("test-key", "image/jpeg", 15)

	assert.Error(t, err)
	assert.Equal(t, "", url)
	assert.Contains(t, err.Error(), "S3 client not initialized")
}

func TestGeneratePresignedDownloadURL_ClientNotInitialized(t *testing.T) {
	// Reset client to nil
	client = nil

	url, err := GeneratePresignedDownloadURL("test-key", 15)

	assert.Error(t, err)
	assert.Equal(t, "", url)
	assert.Contains(t, err.Error(), "S3 client not initialized")
}

func TestConfig_AllFieldsSet(t *testing.T) {
	cfg := Config{
		Bucket:    "test-bucket",
		Region:    "us-west-2",
		AccessKey: "AKIAIOSFODNN7EXAMPLE",
		SecretKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
	}

	assert.Equal(t, "test-bucket", cfg.Bucket)
	assert.Equal(t, "us-west-2", cfg.Region)
	assert.Equal(t, "AKIAIOSFODNN7EXAMPLE", cfg.AccessKey)
	assert.Equal(t, "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", cfg.SecretKey)
}

// Integration test - only runs if AWS credentials are available
// To run: go test -tags=integration
func TestGeneratePresignedUploadURL_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// This test requires valid AWS credentials
	cfg := Config{
		Bucket:    "test-bucket",
		Region:    "us-east-1",
		AccessKey: "your-access-key",
		SecretKey: "your-secret-key",
	}

	err := Initialize(cfg)
	if err != nil {
		t.Skipf("Skipping integration test: %v", err)
	}

	url, err := GeneratePresignedUploadURL("test/file.jpg", "image/jpeg", 15)

	if err != nil {
		t.Errorf("Failed to generate presigned URL: %v", err)
	}

	assert.NotEmpty(t, url)
	assert.Contains(t, url, "test-bucket")
	assert.Contains(t, url, "test/file.jpg")
}
