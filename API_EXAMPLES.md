# Foodloose API Examples

This document provides example API requests and responses for the Foodloose backend.

## Base URL

```
http://localhost:8080/api/v1
```

## Authentication

All authenticated endpoints require a Bearer token in the Authorization header:

```
Authorization: Bearer <your_jwt_token>
```

---

## Authentication Endpoints

### 1. Firebase Authentication

Exchange a Firebase ID token for a JWT token.

**Request:**
```bash
POST /api/v1/auth/firebase
Content-Type: application/json

{
  "firebase_token": "eyJhbGciOiJSUzI1NiIsImtpZCI6..."
}
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "firebase_uid": "firebase-uid-123",
    "handle": "john_doe",
    "name": "John Doe",
    "email": "john@example.com",
    "avatar_url": null,
    "bio": null,
    "is_admin": false,
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

---

## User Endpoints

### 2. Get Current User Profile

**Request:**
```bash
GET /api/v1/users/me
Authorization: Bearer <token>
```

**Response:**
```json
{
  "id": 1,
  "firebase_uid": "firebase-uid-123",
  "handle": "john_doe",
  "name": "John Doe",
  "email": "john@example.com",
  "avatar_url": "https://example.com/avatar.jpg",
  "bio": "Food enthusiast and home chef",
  "is_admin": false,
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

### 3. Update Current User Profile

**Request:**
```bash
PATCH /api/v1/users/me
Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "John Smith",
  "bio": "Passionate about cooking and sharing recipes",
  "avatar_url": "https://example.com/new-avatar.jpg"
}
```

**Response:**
```json
{
  "id": 1,
  "handle": "john_doe",
  "name": "John Smith",
  "bio": "Passionate about cooking and sharing recipes",
  "avatar_url": "https://example.com/new-avatar.jpg",
  ...
}
```

### 4. Follow a User

**Request:**
```bash
POST /api/v1/users/2/follow
Authorization: Bearer <token>
```

**Response:**
```json
{
  "message": "User followed successfully"
}
```

### 5. Unfollow a User

**Request:**
```bash
DELETE /api/v1/users/2/follow
Authorization: Bearer <token>
```

**Response:**
```json
{
  "message": "User unfollowed successfully"
}
```

---

## Post Endpoints

### 6. Create a Post

**Request:**
```bash
POST /api/v1/posts
Authorization: Bearer <token>
Content-Type: application/json

{
  "type": "photo",
  "title": "My Delicious Pasta",
  "caption": "Homemade carbonara with fresh ingredients!",
  "media_urls": ["https://example.com/pasta.jpg"],
  "tags": ["pasta", "italian", "homemade"],
  "visibility": "public",
  "allow_comments": true
}
```

**Response:**
```json
{
  "id": 1,
  "author_id": 1,
  "author": {
    "id": 1,
    "handle": "john_doe",
    "name": "John Doe",
    "avatar_url": "https://example.com/avatar.jpg"
  },
  "type": "photo",
  "title": "My Delicious Pasta",
  "caption": "Homemade carbonara with fresh ingredients!",
  "media_urls": ["https://example.com/pasta.jpg"],
  "tags": ["pasta", "italian", "homemade"],
  "visibility": "public",
  "allow_comments": true,
  "like_count": 0,
  "comment_count": 0,
  "save_count": 0,
  "status": "active",
  "created_at": "2024-01-01T12:00:00Z",
  "updated_at": "2024-01-01T12:00:00Z"
}
```

### 7. Get a Post

**Request:**
```bash
GET /api/v1/posts/1
Authorization: Bearer <token>
```

**Response:**
```json
{
  "id": 1,
  "author": {
    "id": 1,
    "handle": "john_doe",
    "name": "John Doe"
  },
  "type": "photo",
  "title": "My Delicious Pasta",
  "caption": "Homemade carbonara with fresh ingredients!",
  "media_urls": ["https://example.com/pasta.jpg"],
  "tags": ["pasta", "italian", "homemade"],
  "like_count": 42,
  "comment_count": 5,
  ...
}
```

### 8. Like a Post

**Request:**
```bash
POST /api/v1/posts/1/like
Authorization: Bearer <token>
```

**Response:**
```json
{
  "message": "Post liked successfully"
}
```

### 9. Create a Comment

**Request:**
```bash
POST /api/v1/posts/1/comments
Authorization: Bearer <token>
Content-Type: application/json

{
  "text": "This looks amazing! Can you share the recipe?"
}
```

**Response:**
```json
{
  "id": 1,
  "post_id": 1,
  "user_id": 2,
  "user": {
    "id": 2,
    "handle": "jane_smith",
    "name": "Jane Smith"
  },
  "text": "This looks amazing! Can you share the recipe?",
  "created_at": "2024-01-01T12:30:00Z"
}
```

---

## Recipe Endpoints

### 10. Create a Recipe

**Request:**
```bash
POST /api/v1/recipes
Authorization: Bearer <token>
Content-Type: application/json

{
  "title": "Classic Carbonara",
  "description": "Traditional Italian pasta dish",
  "ingredients": {
    "pasta": "400g spaghetti",
    "eggs": "4 large eggs",
    "cheese": "100g Pecorino Romano",
    "guanciale": "150g guanciale"
  },
  "steps": {
    "1": "Cook pasta in salted water",
    "2": "Fry guanciale until crispy",
    "3": "Mix eggs and cheese",
    "4": "Combine everything off heat"
  },
  "prep_time": 10,
  "cook_time": 20,
  "servings": 4,
  "difficulty": "medium",
  "is_public": true
}
```

**Response:**
```json
{
  "id": 1,
  "owner_id": 1,
  "owner": {
    "id": 1,
    "handle": "john_doe",
    "name": "John Doe"
  },
  "title": "Classic Carbonara",
  "description": "Traditional Italian pasta dish",
  "ingredients": {...},
  "steps": {...},
  "prep_time": 10,
  "cook_time": 20,
  "servings": 4,
  "difficulty": "medium",
  "is_public": true,
  "created_at": "2024-01-01T12:00:00Z"
}
```

---

## Feed Endpoints

### 11. Get Personalized Feed

**Request:**
```bash
GET /api/v1/feed?page=1&page_size=20
Authorization: Bearer <token>
```

**Response:**
```json
{
  "data": [
    {
      "id": 1,
      "author": {...},
      "type": "photo",
      "caption": "...",
      ...
    }
  ],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total": 100,
    "total_pages": 5
  }
}
```

### 12. Get Trending Posts

**Request:**
```bash
GET /api/v1/feed/trending?page=1&page_size=20
Authorization: Bearer <token>
```

### 13. Search

**Request:**
```bash
GET /api/v1/search?q=pasta&type=all&limit=10
Authorization: Bearer <token>
```

**Response:**
```json
{
  "users": [...],
  "posts": [...],
  "recipes": [...]
}
```

---

## Messaging Endpoints

### 14. Create a Conversation

**Request:**
```bash
POST /api/v1/conversations
Authorization: Bearer <token>
Content-Type: application/json

{
  "participant_ids": [2, 3]
}
```

### 15. Send a Message

**Request:**
```bash
POST /api/v1/conversations/1/messages
Authorization: Bearer <token>
Content-Type: application/json

{
  "text": "Hey! How are you?"
}
```

---

## Admin Endpoints

### 16. Get Reports (Admin Only)

**Request:**
```bash
GET /api/v1/admin/reports?status=pending&page=1&page_size=20
Authorization: Bearer <admin_token>
```

### 17. Moderate a Post (Admin Only)

**Request:**
```bash
PATCH /api/v1/admin/posts/1
Authorization: Bearer <admin_token>
Content-Type: application/json

{
  "status": "hidden"
}
```

---

## Error Responses

All errors follow this format:

```json
{
  "error": {
    "code": "ERROR_CODE",
    "message": "Human readable error message",
    "details": {}
  }
}
```

Common error codes:
- `UNAUTHORIZED` - Missing or invalid authentication
- `FORBIDDEN` - Insufficient permissions
- `NOT_FOUND` - Resource not found
- `INVALID_REQUEST` - Invalid request body
- `DATABASE_ERROR` - Database operation failed

