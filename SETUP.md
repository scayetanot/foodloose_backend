# Foodloose Backend - Setup Guide

This guide will help you set up and run the Foodloose backend application.

## Prerequisites

Before you begin, ensure you have the following installed:

- **Go 1.21+**: [Download Go](https://golang.org/dl/)
- **PostgreSQL 15+**: [Download PostgreSQL](https://www.postgresql.org/download/)
- **Redis 7+**: [Download Redis](https://redis.io/download)
- **Docker & Docker Compose** (optional): [Download Docker](https://www.docker.com/products/docker-desktop)

## Quick Start with Docker Compose (Recommended)

The easiest way to get started is using Docker Compose, which will set up PostgreSQL, Redis, and the backend automatically.

### 1. Set up Firebase

1. Go to [Firebase Console](https://console.firebase.google.com)
2. Create a new project or select an existing one
3. Go to **Project Settings** → **Service Accounts**
4. Click **Generate New Private Key**
5. Save the downloaded JSON file as `firebase-credentials.json` in the project root

### 2. Configure Environment Variables

```bash
cp .env.example .env
```

The default `.env.example` values work with Docker Compose. You only need to update:
- `JWT_SECRET`: Change to a strong random string for production
- Firebase credentials path is already set correctly

### 3. Start the Application

```bash
make docker-up
# or
docker-compose up -d
```

This will start:
- PostgreSQL on `localhost:5432`
- Redis on `localhost:6379`
- Backend API on `localhost:8080`

### 4. Access the API

- **API Base URL**: http://localhost:8080/api/v1
- **Swagger Documentation**: http://localhost:8080/docs/index.html
- **Health Check**: http://localhost:8080/health

### 5. View Logs

```bash
make docker-logs
# or
docker-compose logs -f backend
```

### 6. Stop the Application

```bash
make docker-down
# or
docker-compose down
```

## Manual Setup (Without Docker)

If you prefer to run the services manually:

### 1. Install Dependencies

```bash
make install
# or
go mod download
```

### 2. Set up PostgreSQL

Create a database for the application:

```sql
CREATE DATABASE foodloose;
CREATE USER foodloose WITH PASSWORD 'password';
GRANT ALL PRIVILEGES ON DATABASE foodloose TO foodloose;
```

### 3. Set up Redis

Start Redis server:

```bash
redis-server
```

### 4. Configure Environment Variables

```bash
cp .env.example .env
```

Edit `.env` and update the following:

```env
DATABASE_URL=postgres://foodloose:password@localhost:5432/foodloose?sslmode=disable
REDIS_URL=redis://localhost:6379
FIREBASE_CREDENTIALS_PATH=./firebase-credentials.json
JWT_SECRET=your-super-secret-jwt-key-change-this
```

### 5. Run the Application

```bash
make run
# or
go run ./cmd/server/main.go
```

The server will:
- Automatically create database tables
- Create indexes
- Start listening on port 8080

## Testing the API

### 1. Using Swagger UI

Open http://localhost:8080/docs/index.html in your browser to access the interactive API documentation.

### 2. Using cURL

#### Authenticate with Firebase

First, get a Firebase ID token from your mobile app or Firebase SDK, then:

```bash
curl -X POST http://localhost:8080/api/v1/auth/firebase \
  -H "Content-Type: application/json" \
  -d '{
    "firebase_token": "YOUR_FIREBASE_ID_TOKEN"
  }'
```

Response:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "handle": "john_doe",
    "name": "John Doe",
    "email": "john@example.com"
  }
}
```

#### Get Current User Profile

```bash
curl -X GET http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

#### Create a Post

```bash
curl -X POST http://localhost:8080/api/v1/posts \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "type": "photo",
    "caption": "My delicious meal!",
    "media_urls": ["https://example.com/photo.jpg"],
    "tags": ["food", "delicious"],
    "visibility": "public"
  }'
```

## Database Migrations

The application automatically runs migrations on startup. The following tables will be created:

- `users` - User accounts
- `posts` - Social media posts
- `recipes` - Recipe data
- `cookbook_entries` - User's saved recipes
- `comments` - Post comments
- `likes` - Post likes
- `follows` - User follow relationships
- `blocks` - User block relationships
- `saved_posts` - User's saved posts
- `notifications` - User notifications
- `conversations` - Message conversations
- `conversation_participants` - Conversation members
- `messages` - Chat messages
- `reports` - Content reports

## Development

### Generate Swagger Documentation

After making changes to API endpoints:

```bash
make swagger
```

### Build the Application

```bash
make build
```

The binary will be created at `bin/server`.

### Run Tests

```bash
make test
```

### Format Code

```bash
make format
```

## Troubleshooting

### Database Connection Issues

If you see database connection errors:

1. Verify PostgreSQL is running:
   ```bash
   psql -U foodloose -d foodloose
   ```

2. Check the `DATABASE_URL` in `.env` matches your PostgreSQL configuration

3. Ensure the database exists:
   ```sql
   CREATE DATABASE foodloose;
   ```

### Redis Connection Issues

If you see Redis connection errors:

1. Verify Redis is running:
   ```bash
   redis-cli ping
   ```
   Should return `PONG`

2. Check the `REDIS_URL` in `.env`

### Firebase Authentication Issues

If Firebase authentication fails:

1. Verify `firebase-credentials.json` exists and is valid
2. Check the `FIREBASE_CREDENTIALS_PATH` in `.env`
3. Ensure the Firebase project is properly configured

### Port Already in Use

If port 8080 is already in use:

1. Change the `PORT` in `.env` to a different port
2. Or stop the process using port 8080:
   ```bash
   lsof -ti:8080 | xargs kill
   ```

## Production Deployment

### Environment Variables

For production, ensure you set:

```env
ENVIRONMENT=production
JWT_SECRET=<strong-random-secret>
ALLOWED_ORIGINS=https://yourdomain.com
DATABASE_URL=<production-database-url>
REDIS_URL=<production-redis-url>
```

### Security Checklist

- [ ] Use strong `JWT_SECRET`
- [ ] Configure proper CORS `ALLOWED_ORIGINS`
- [ ] Use SSL/TLS for database connections
- [ ] Enable HTTPS
- [ ] Set up rate limiting
- [ ] Configure proper logging
- [ ] Set up monitoring and alerts
- [ ] Use managed PostgreSQL and Redis services
- [ ] Configure backup strategies
- [ ] Set up CDN for media files

### Docker Deployment

Build and push the Docker image:

```bash
docker build -t foodloose-backend:latest .
docker tag foodloose-backend:latest your-registry/foodloose-backend:latest
docker push your-registry/foodloose-backend:latest
```

## Support

For issues and questions:
- Check the [README.md](README.md) for general information
- Review the API documentation at `/docs`
- Open an issue on GitHub

## License

MIT

