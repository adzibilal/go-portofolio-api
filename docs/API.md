# Portfolio API Documentation

## Base URL
```
http://localhost:8080
```

## Authentication
API menggunakan JWT (JSON Web Token) untuk autentikasi. Untuk endpoint yang memerlukan autentikasi, tambahkan header:
```
Authorization: Bearer <your-jwt-token>
```

## Endpoints

### Authentication

#### POST /api/auth/login
Login untuk mendapatkan token JWT.

**Request Body:**
```json
{
  "username": "admin",
  "password": "password123"
}
```

**Response:**
```json
{
  "message": "Login successful",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "username": "admin",
    "email": "admin@example.com"
  }
}
```

#### POST /api/auth/register
Register user baru.

**Request Body:**
```json
{
  "username": "newuser",
  "email": "newuser@example.com",
  "password": "password123"
}
```

#### GET /api/auth/profile
Get profile user yang sedang login (memerlukan autentikasi).

### Portfolio

#### GET /api/portfolio
Get semua portfolio.

**Response:**
```json
{
  "message": "Portfolios retrieved successfully",
  "data": [
    {
      "id": 1,
      "title": "Portfolio Project",
      "description": "A sample portfolio project",
      "image_url": "https://example.com/image.jpg",
      "project_url": "https://example.com/project",
      "github_url": "https://github.com/user/project",
      "technologies": ["Go", "Gin", "PostgreSQL"],
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  ]
}
```

#### GET /api/portfolio/:id
Get portfolio berdasarkan ID.

#### POST /api/portfolio
Create portfolio baru (memerlukan autentikasi).

**Request Body:**
```json
{
  "title": "New Project",
  "description": "Project description",
  "image_url": "https://example.com/image.jpg",
  "project_url": "https://example.com/project",
  "github_url": "https://github.com/user/project",
  "technologies": ["Go", "React", "PostgreSQL"]
}
```

#### PUT /api/portfolio/:id
Update portfolio (memerlukan autentikasi).

#### DELETE /api/portfolio/:id
Delete portfolio (memerlukan autentikasi).

### Blog

#### GET /api/blog
Get semua artikel blog.

#### GET /api/blog/published
Get hanya artikel yang sudah dipublish.

#### GET /api/blog/:id
Get artikel blog berdasarkan ID.

#### GET /api/blog/slug/:slug
Get artikel blog berdasarkan slug.

#### POST /api/blog
Create artikel blog baru (memerlukan autentikasi).

**Request Body:**
```json
{
  "title": "Sample Blog Post",
  "content": "This is the content of the blog post...",
  "excerpt": "Short excerpt of the blog post",
  "image_url": "https://example.com/image.jpg",
  "slug": "sample-blog-post",
  "status": "draft"
}
```

#### PUT /api/blog/:id
Update artikel blog (memerlukan autentikasi).

#### DELETE /api/blog/:id
Delete artikel blog (memerlukan autentikasi).

### Health Check

#### GET /health
Check status API.

**Response:**
```json
{
  "status": "ok",
  "message": "Portfolio API is running"
}
```

## Error Responses

### 400 Bad Request
```json
{
  "error": "Invalid request data"
}
```

### 401 Unauthorized
```json
{
  "error": "Invalid token"
}
```

### 404 Not Found
```json
{
  "error": "Portfolio not found"
}
```

### 500 Internal Server Error
```json
{
  "error": "Failed to fetch portfolios"
}
```

## Environment Variables

```env
# Database Configuration
DATABASE_URL=postgresql://user:password@host:port/database

# Server Configuration
SERVER_PORT=8080
SERVER_HOST=localhost

# JWT Configuration
JWT_SECRET=your-secret-key-here
JWT_EXPIRY=24h

# CORS Configuration
ALLOWED_ORIGINS=http://localhost:3000,https://yourdomain.com

# Database Type
DB_TYPE=postgres
``` 