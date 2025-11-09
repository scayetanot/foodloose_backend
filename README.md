# Foodloose Backend

A Go-based backend API for a food social media application with recipe sharing, posts, messaging, and more.

## Features

- 🔐 **Firebase Authentication** - Secure authentication with Firebase ID tokens
- 👥 **User Management** - User profiles, follow/unfollow, blocking
- 📸 **Posts** - Create and share photo/video posts with media uploads
- 🍳 **Recipes** - Create, share, and save recipes to personal cookbook
- 💬 **Messaging** - Direct messaging and conversations
- 🔔 **Notifications** - Real-time notifications for likes, comments, follows
- 🔍 **Search** - Search across users, posts, and recipes
- 📊 **Feed** - Personalized feed, trending posts, and explore page
- 🛡️ **Moderation** - Content reporting and admin moderation tools
- 📁 **Flexible Storage** - Support for both local filesystem and AWS S3 storage
- 📚 **API Documentation** - Auto-generated Swagger/OpenAPI documentation

## Tech Stack

- **Language**: Go 1.21+
- **Web Framework**: Gin
- **Database**: PostgreSQL with GORM
- **Cache**: Redis
- **Authentication**: Firebase Admin SDK + JWT
- **Storage**: Local filesystem or AWS S3 (configurable)
- **Documentation**: Swagger/OpenAPI 3.0
- **Containerization**: Docker & Docker Compose

## Project Structure

```
.
├── cmd/
│   └── server/          # Application entry point
├── internal/
│   ├── config/          # Configuration management
│   ├── database/        # Database connection and migrations
│   ├── firebase/        # Firebase authentication
│   ├── handlers/        # HTTP request handlers
│   ├── middleware/      # HTTP middleware
│   ├── models/          # Database models
│   ├── redis/           # Redis client
│   ├── storage/         # Storage backends (local/S3)
│   └── utils/           # Utility functions
├── .env.example         # Environment variables template
├── docker-compose.yml   # Docker Compose configuration
├── Dockerfile           # Docker build configuration
├── Makefile            # Build and development commands
└── README.md           # This file
```

## Prerequisites

- Go 1.21 or higher
- PostgreSQL 15+
- Redis 7+
- Firebase project with service account credentials
- Docker & Docker Compose (optional, for containerized deployment)

## Getting Started

### 1. Clone the repository

```bash
git clone <repository-url>
cd foodloose_backend
```

### 2. Install dependencies

```bash
make install
# or
go mod download
```

### 3. Set up environment variables

```bash
cp .env.example .env
```

Edit `.env` and configure:
- `DATABASE_URL`: PostgreSQL connection string
- `REDIS_URL`: Redis connection string
- `FIREBASE_CREDENTIALS_PATH`: Path to Firebase service account JSON
- `JWT_SECRET`: Secret key for JWT signing
- `STORAGE_TYPE`: Storage backend (`local` or `s3`)
  - For local: Set `LOCAL_STORAGE_PATH` and `LOCAL_STORAGE_URL`
  - For S3: Set `S3_BUCKET`, `S3_REGION`, `S3_ACCESS_KEY`, `S3_SECRET_KEY`
- Other configuration as needed

**Storage Configuration:**
- **Local Storage (Default)**: Files stored on filesystem, perfect for development
- **S3 Storage**: Files stored on AWS S3, recommended for production
- See [STORAGE.md](./STORAGE.md) for detailed storage configuration guide

### 4. Set up Firebase

1. Create a Firebase project at https://console.firebase.google.com
2. Generate a service account key (Project Settings → Service Accounts)
3. Download the JSON file and save it as `firebase-credentials.json`
4. Update `FIREBASE_CREDENTIALS_PATH` in `.env`

### 5. Run with Docker Compose (Recommended)

```bash
make docker-up
# or
docker-compose up -d
```

This will start:
- PostgreSQL on port 5432
- Redis on port 6379
- Backend API on port 8080

### 6. Run locally (without Docker)

Ensure PostgreSQL and Redis are running, then:

```bash
make run
# or
go run ./cmd/server/main.go
```

## API Documentation

Once the server is running, access the Swagger UI at:

```
http://localhost:8080/docs/index.html
```

## Available Make Commands

```bash
make help              # Show all available commands
make install           # Install dependencies
make build             # Build the application
make run               # Run the application
make test              # Run tests
make test-coverage     # Run tests with coverage
make swagger           # Generate Swagger docs
make docker-up         # Start Docker containers
make docker-down       # Stop Docker containers
make docker-logs       # View Docker logs
make docker-rebuild    # Rebuild Docker containers
make lint              # Run linter
make format            # Format code
```

## API Endpoints

### Authentication
- `POST /api/v1/auth/firebase` - Authenticate with Firebase ID token

### Users
- `GET /api/v1/users/me` - Get current user profile
- `PATCH /api/v1/users/me` - Update current user profile
- `GET /api/v1/users/:id` - Get user by ID
- `POST /api/v1/users/:id/follow` - Follow user
- `DELETE /api/v1/users/:id/follow` - Unfollow user
- `POST /api/v1/users/:id/block` - Block user
- `DELETE /api/v1/users/:id/block` - Unblock user

### Posts
- `POST /api/v1/posts` - Create post
- `GET /api/v1/posts/:id` - Get post
- `DELETE /api/v1/posts/:id` - Delete post
- `POST /api/v1/posts/:id/like` - Like post
- `DELETE /api/v1/posts/:id/like` - Unlike post
- `GET /api/v1/posts/:id/comments` - Get comments
- `POST /api/v1/posts/:id/comments` - Create comment
- `POST /api/v1/posts/:id/save` - Save post
- `DELETE /api/v1/posts/:id/save` - Unsave post

### Recipes
- `POST /api/v1/recipes` - Create recipe
- `GET /api/v1/recipes/:id` - Get recipe

### Cookbook
- `GET /api/v1/cookbook` - Get user's cookbook
- `POST /api/v1/cookbook/:recipeId` - Add recipe to cookbook
- `DELETE /api/v1/cookbook/:recipeId` - Remove recipe from cookbook

### Feed
- `GET /api/v1/feed` - Get personalized feed
- `GET /api/v1/feed/trending` - Get trending posts
- `GET /api/v1/explore` - Get explore feed
- `GET /api/v1/tags/:tag/posts` - Get posts by tag
- `GET /api/v1/suggested/users` - Get suggested users
- `GET /api/v1/suggested/recipes` - Get suggested recipes

### Search
- `GET /api/v1/search?q=query` - Search users, posts, recipes

### Notifications
- `GET /api/v1/notifications` - Get notifications
- `POST /api/v1/notifications/:id/read` - Mark notification as read

### Messaging
- `GET /api/v1/conversations` - Get conversations
- `POST /api/v1/conversations` - Create conversation
- `GET /api/v1/conversations/:id/messages` - Get messages
- `POST /api/v1/conversations/:id/messages` - Send message

### Reports
- `POST /api/v1/reports` - Create report

### Admin
- `GET /api/v1/admin/reports` - Get all reports (admin only)
- `PATCH /api/v1/admin/reports/:id` - Update report status (admin only)
- `PATCH /api/v1/admin/posts/:id` - Moderate post (admin only)

## Database Schema

The application uses PostgreSQL with the following main tables:
- `users` - User accounts and profiles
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

## Environment Variables

See `.env.example` for all available configuration options.

## Development

### Generate Swagger Documentation

After making changes to API endpoints:

```bash
make swagger
```

### Run Tests

```bash
make test
```

### Code Formatting

```bash
make format
```

## Deployment

### Docker Deployment

1. Build the Docker image:
```bash
docker build -t foodloose-backend .
```

2. Run with docker-compose:
```bash
docker-compose up -d
```

### Production Considerations

- Set `ENVIRONMENT=production` in environment variables
- Use strong `JWT_SECRET`
- Configure proper CORS `ALLOWED_ORIGINS`
- Set up SSL/TLS certificates
- Use managed PostgreSQL and Redis services
- Configure proper backup strategies
- Set up monitoring and logging
- Implement rate limiting
- Configure CDN for media files

## License

MIT

## Support

For issues and questions, please open an issue on GitHub.