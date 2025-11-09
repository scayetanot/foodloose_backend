# Storage Configuration Guide

The Foodloose backend supports two storage backends for media files:

1. **Local Storage** - Files stored on the local filesystem (default, suitable for development and single-server deployments)
2. **S3 Storage** - Files stored on AWS S3 (recommended for production and distributed deployments)

## Configuration

Storage type is configured via the `STORAGE_TYPE` environment variable in your `.env` file.

### Local Storage (Default)

Local storage saves uploaded files to the local filesystem and serves them via HTTP.

**Environment Variables:**
```bash
STORAGE_TYPE=local
LOCAL_STORAGE_PATH=./uploads          # Directory where files will be stored
LOCAL_STORAGE_URL=http://localhost:8080/uploads  # Base URL for accessing files
```

**Advantages:**
- No external dependencies
- Zero cost
- Simple setup
- Perfect for development and testing
- Works on laptops and single-server deployments

**How it works:**
1. Client requests a presigned upload URL from `/api/v1/media/presign`
2. Server generates a temporary token and returns an upload URL like: `http://localhost:8080/uploads/upload?token=xxx`
3. Client uploads the file to that URL using multipart/form-data
4. Server validates the token and saves the file to `LOCAL_STORAGE_PATH`
5. File is accessible at `http://localhost:8080/uploads/{path}`

**Example Request Flow:**

```bash
# 1. Get presigned URL
curl -X POST http://localhost:8080/api/v1/media/presign \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "content_type": "image/jpeg",
    "file_size": 1024000
  }'

# Response:
{
  "upload_url": "http://localhost:8080/uploads/upload?token=abc123...",
  "file_url": "http://localhost:8080/uploads/uploads/1/2025/01/uuid.jpg",
  "key": "uploads/1/2025/01/uuid.jpg",
  "expires_at": "2025-01-09T12:15:00Z"
}

# 2. Upload file
curl -X POST "http://localhost:8080/uploads/upload?token=abc123..." \
  -F "file=@photo.jpg"

# Response:
{
  "message": "File uploaded successfully",
  "url": "http://localhost:8080/uploads/uploads/1/2025/01/uuid.jpg"
}

# 3. Access file
curl http://localhost:8080/uploads/uploads/1/2025/01/uuid.jpg
```

### S3 Storage (Production)

S3 storage uses AWS S3 for file storage with presigned URLs for direct client uploads.

**Environment Variables:**
```bash
STORAGE_TYPE=s3
S3_BUCKET=your-bucket-name
S3_REGION=us-east-1
S3_ACCESS_KEY=your-access-key
S3_SECRET_KEY=your-secret-key
```

**Advantages:**
- Scalable and distributed
- High availability
- CDN integration
- Automatic backups
- Recommended for production

**How it works:**
1. Client requests a presigned upload URL from `/api/v1/media/presign`
2. Server generates an AWS S3 presigned PUT URL (valid for 15 minutes)
3. Client uploads the file **directly to S3** using the presigned URL
4. File is accessible at the S3 URL

**Example Request Flow:**

```bash
# 1. Get presigned URL
curl -X POST http://localhost:8080/api/v1/media/presign \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "content_type": "image/jpeg",
    "file_size": 1024000
  }'

# Response:
{
  "upload_url": "https://your-bucket.s3.us-east-1.amazonaws.com/uploads/1/2025/01/uuid.jpg?X-Amz-Algorithm=...",
  "file_url": "https://your-bucket.s3.us-east-1.amazonaws.com/uploads/1/2025/01/uuid.jpg",
  "key": "uploads/1/2025/01/uuid.jpg",
  "expires_at": "2025-01-09T12:15:00Z"
}

# 2. Upload file directly to S3
curl -X PUT "https://your-bucket.s3.us-east-1.amazonaws.com/uploads/1/2025/01/uuid.jpg?X-Amz-Algorithm=..." \
  -H "Content-Type: image/jpeg" \
  --data-binary @photo.jpg

# 3. Access file
curl https://your-bucket.s3.us-east-1.amazonaws.com/uploads/1/2025/01/uuid.jpg
```

## File Organization

Both storage backends organize files in the same structure:

```
uploads/
  └── {user_id}/
      └── {year}/
          └── {month}/
              └── {uuid}.{ext}
```

Example: `uploads/123/2025/01/a1b2c3d4-e5f6-7890-abcd-ef1234567890.jpg`

## Supported File Types

### Images
- `image/jpeg` (.jpg)
- `image/png` (.png)
- `image/gif` (.gif)
- `image/webp` (.webp)

### Videos
- `video/mp4` (.mp4)
- `video/quicktime` (.mov)
- `video/webm` (.webm)

## File Size Limits

Default maximum file size: **50MB**

Configure via `MAX_UPLOAD_SIZE` environment variable (in bytes):
```bash
MAX_UPLOAD_SIZE=52428800  # 50MB
```

## Security

### Token Expiration
- Presigned URLs expire after **15 minutes**
- Upload tokens (local storage) expire after **15 minutes**
- Expired tokens are automatically cleaned up

### Validation
- Content type validation (whitelist)
- File size validation
- User authentication required
- Token validation for local uploads

## Switching Between Storage Backends

To switch from local to S3 or vice versa:

1. Update `.env` file:
   ```bash
   # Change from:
   STORAGE_TYPE=local
   
   # To:
   STORAGE_TYPE=s3
   ```

2. Restart the server:
   ```bash
   make restart
   ```

3. **Note:** Existing files will not be automatically migrated. You'll need to:
   - Keep both storage backends accessible during migration
   - Write a migration script to copy files from local to S3
   - Update database URLs to point to new storage location

## Development vs Production

### Development (Laptop/Local)
```bash
STORAGE_TYPE=local
LOCAL_STORAGE_PATH=./uploads
LOCAL_STORAGE_URL=http://localhost:8080/uploads
```

### Production (Cloud)
```bash
STORAGE_TYPE=s3
S3_BUCKET=foodloose-production
S3_REGION=us-east-1
S3_ACCESS_KEY=AKIA...
S3_SECRET_KEY=...
```

## Troubleshooting

### Local Storage Issues

**Problem:** Files not accessible
- Check that `LOCAL_STORAGE_PATH` directory exists and has write permissions
- Verify `LOCAL_STORAGE_URL` matches your server's public URL

**Problem:** Upload fails with "invalid token"
- Token may have expired (15 minute limit)
- Request a new presigned URL

### S3 Storage Issues

**Problem:** "Failed to generate upload URL"
- Verify S3 credentials are correct
- Check IAM permissions (need `s3:PutObject` and `s3:GetObject`)
- Verify bucket exists and region is correct

**Problem:** CORS errors when uploading
- Configure S3 bucket CORS policy:
```json
[
  {
    "AllowedHeaders": ["*"],
    "AllowedMethods": ["PUT", "GET"],
    "AllowedOrigins": ["*"],
    "ExposeHeaders": []
  }
]
```

## API Reference

See [API_EXAMPLES.md](./API_EXAMPLES.md) for complete API documentation including media upload endpoints.

