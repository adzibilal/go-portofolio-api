# 🧪 CURL Test Commands - Portfolio API

Dokumentasi lengkap untuk testing API menggunakan curl commands.

## 📋 Prerequisites

1. Pastikan aplikasi berjalan di `http://localhost:8080`
2. Install `jq` untuk formatting JSON response (optional):
   ```bash
   # Ubuntu/Debian
   sudo apt install jq
   
   # macOS
   brew install jq
   ```

## 🔐 Authentication Tests

### 1. Register User
```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "email": "admin@example.com",
    "password": "password123"
  }' | jq '.'
```

**Expected Response:**
```json
{
  "message": "User registered successfully",
  "user": {
    "id": 1,
    "username": "admin",
    "email": "admin@example.com"
  }
}
```

### 2. Login User
```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "password123"
  }' | jq '.'
```

**Expected Response:**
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

### 3. Get User Profile (Protected Route)
```bash
# Simpan token dari login response
TOKEN="eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."

curl -X GET http://localhost:8080/api/auth/profile \
  -H "Authorization: Bearer $TOKEN" | jq '.'
```

**Expected Response:**
```json
{
  "user": {
    "id": 1,
    "username": "admin",
    "email": "admin@example.com"
  }
}
```

## 📁 Portfolio Tests

### 1. Create Portfolio (Protected Route)
```bash
curl -X POST http://localhost:8080/api/portfolio \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "title": "E-Commerce Platform",
    "description": "A full-stack e-commerce platform built with modern technologies",
    "image_url": "https://example.com/ecommerce.jpg",
    "project_url": "https://ecommerce-demo.com",
    "github_url": "https://github.com/admin/ecommerce-platform",
    "technologies": ["React", "Node.js", "PostgreSQL", "Redis"]
  }' | jq '.'
```

**Expected Response:**
```json
{
  "message": "Portfolio created successfully",
  "data": {
    "id": 1,
    "title": "E-Commerce Platform",
    "description": "A full-stack e-commerce platform built with modern technologies",
    "image_url": "https://example.com/ecommerce.jpg",
    "project_url": "https://ecommerce-demo.com",
    "github_url": "https://github.com/admin/ecommerce-platform",
    "technologies": ["React", "Node.js", "PostgreSQL", "Redis"],
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

### 2. Get All Portfolios (Public Route)
```bash
curl -X GET http://localhost:8080/api/portfolio | jq '.'
```

**Expected Response:**
```json
{
  "message": "Portfolios retrieved successfully",
  "data": [
    {
      "id": 1,
      "title": "E-Commerce Platform",
      "description": "A full-stack e-commerce platform built with modern technologies",
      "image_url": "https://example.com/ecommerce.jpg",
      "project_url": "https://ecommerce-demo.com",
      "github_url": "https://github.com/admin/ecommerce-platform",
      "technologies": ["React", "Node.js", "PostgreSQL", "Redis"],
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  ]
}
```

### 3. Get Portfolio by ID (Public Route)
```bash
curl -X GET http://localhost:8080/api/portfolio/1 | jq '.'
```

### 4. Update Portfolio (Protected Route)
```bash
curl -X PUT http://localhost:8080/api/portfolio/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "title": "E-Commerce Platform v2.0",
    "description": "Updated description with new features",
    "technologies": ["React", "Node.js", "PostgreSQL", "Redis", "Docker"]
  }' | jq '.'
```

### 5. Delete Portfolio (Protected Route)
```bash
curl -X DELETE http://localhost:8080/api/portfolio/1 \
  -H "Authorization: Bearer $TOKEN" | jq '.'
```

**Expected Response:**
```json
{
  "message": "Portfolio deleted successfully"
}
```

## 📝 Blog Tests

### 1. Create Blog Post (Protected Route)
```bash
curl -X POST http://localhost:8080/api/blog \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "title": "Getting Started with Go and Gin",
    "content": "Go is a powerful programming language that makes it easy to build simple, reliable, and efficient software. In this post, we will explore how to build a REST API using Go and the Gin web framework...",
    "excerpt": "Learn how to build REST APIs with Go and Gin framework",
    "image_url": "https://example.com/go-gin.jpg",
    "slug": "getting-started-with-go-and-gin",
    "status": "published"
  }' | jq '.'
```

**Expected Response:**
```json
{
  "message": "Blog created successfully",
  "data": {
    "id": 1,
    "title": "Getting Started with Go and Gin",
    "content": "Go is a powerful programming language...",
    "excerpt": "Learn how to build REST APIs with Go and Gin framework",
    "image_url": "https://example.com/go-gin.jpg",
    "slug": "getting-started-with-go-and-gin",
    "status": "published",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

### 2. Get All Blogs (Public Route)
```bash
curl -X GET http://localhost:8080/api/blog | jq '.'
```

### 3. Get Published Blogs Only (Public Route)
```bash
curl -X GET http://localhost:8080/api/blog/published | jq '.'
```

### 4. Get Blog by ID (Public Route)
```bash
curl -X GET http://localhost:8080/api/blog/1 | jq '.'
```

### 5. Get Blog by Slug (Public Route)
```bash
curl -X GET http://localhost:8080/api/blog/slug/getting-started-with-go-and-gin | jq '.'
```

### 6. Update Blog Post (Protected Route)
```bash
curl -X PUT http://localhost:8080/api/blog/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "title": "Getting Started with Go and Gin - Updated",
    "content": "Updated content with more details...",
    "status": "draft"
  }' | jq '.'
```

### 7. Delete Blog Post (Protected Route)
```bash
curl -X DELETE http://localhost:8080/api/blog/1 \
  -H "Authorization: Bearer $TOKEN" | jq '.'
```

## 🏥 Health Check

### Health Check (Public Route)
```bash
curl -X GET http://localhost:8080/health | jq '.'
```

**Expected Response:**
```json
{
  "status": "ok",
  "message": "Portfolio API is running"
}
```

## 🧪 Complete Test Script

Berikut adalah script lengkap untuk testing semua endpoint:

```bash
#!/bin/bash

BASE_URL="http://localhost:8080"

echo "🧪 Testing Portfolio API"
echo "========================"

# 1. Health Check
echo -e "\n1. Health Check"
curl -s "$BASE_URL/health" | jq '.'

# 2. Register User
echo -e "\n2. Register User"
REGISTER_RESPONSE=$(curl -s -X POST "$BASE_URL/api/auth/register" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123"
  }')
echo $REGISTER_RESPONSE | jq '.'

# 3. Login User
echo -e "\n3. Login User"
LOGIN_RESPONSE=$(curl -s -X POST "$BASE_URL/api/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "password123"
  }')
echo $LOGIN_RESPONSE | jq '.'

# Extract token
TOKEN=$(echo $LOGIN_RESPONSE | jq -r '.token')

if [ "$TOKEN" != "null" ] && [ "$TOKEN" != "" ]; then
    echo -e "\n✅ Token obtained: $TOKEN"
    
    # 4. Create Portfolio
    echo -e "\n4. Create Portfolio"
    PORTFOLIO_RESPONSE=$(curl -s -X POST "$BASE_URL/api/portfolio" \
      -H "Content-Type: application/json" \
      -H "Authorization: Bearer $TOKEN" \
      -d '{
        "title": "Test Portfolio",
        "description": "This is a test portfolio",
        "image_url": "https://example.com/image.jpg",
        "project_url": "https://example.com/project",
        "github_url": "https://github.com/test/project",
        "technologies": ["Go", "Gin", "PostgreSQL"]
      }')
    echo $PORTFOLIO_RESPONSE | jq '.'
    
    # 5. Get All Portfolios
    echo -e "\n5. Get All Portfolios"
    curl -s "$BASE_URL/api/portfolio" | jq '.'
    
    # 6. Create Blog
    echo -e "\n6. Create Blog"
    BLOG_RESPONSE=$(curl -s -X POST "$BASE_URL/api/blog" \
      -H "Content-Type: application/json" \
      -H "Authorization: Bearer $TOKEN" \
      -d '{
        "title": "Test Blog Post",
        "content": "This is a test blog post content...",
        "excerpt": "Short excerpt of the blog post",
        "image_url": "https://example.com/blog-image.jpg",
        "slug": "test-blog-post",
        "status": "published"
      }')
    echo $BLOG_RESPONSE | jq '.'
    
    # 7. Get All Blogs
    echo -e "\n7. Get All Blogs"
    curl -s "$BASE_URL/api/blog" | jq '.'
    
    # 8. Get Published Blogs
    echo -e "\n8. Get Published Blogs"
    curl -s "$BASE_URL/api/blog/published" | jq '.'
    
else
    echo -e "\n❌ Failed to get token"
fi

echo -e "\n✅ Testing completed!"
```

## 🚨 Error Testing

### Test Invalid Login
```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "wronguser",
    "password": "wrongpassword"
  }' | jq '.'
```

### Test Unauthorized Access
```bash
curl -X GET http://localhost:8080/api/auth/profile | jq '.'
```

### Test Invalid Token
```bash
curl -X GET http://localhost:8080/api/auth/profile \
  -H "Authorization: Bearer invalid-token" | jq '.'
```

### Test Missing Required Fields
```bash
curl -X POST http://localhost:8080/api/portfolio \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "description": "Missing title field"
  }' | jq '.'
```

## 📊 Response Status Codes

- `200` - Success
- `201` - Created
- `400` - Bad Request
- `401` - Unauthorized
- `404` - Not Found
- `500` - Internal Server Error

## 🔧 Tips

1. **Simpan token untuk testing:**
   ```bash
   export TOKEN="your-jwt-token-here"
   ```

2. **Format JSON response:**
   ```bash
   curl ... | jq '.'
   ```

3. **Verbose output:**
   ```bash
   curl -v ...
   ```

4. **Save response to file:**
   ```bash
   curl ... > response.json
   ```

5. **Test with different data:**
   ```bash
   # Test with different portfolio
   curl -X POST http://localhost:8080/api/portfolio \
     -H "Content-Type: application/json" \
     -H "Authorization: Bearer $TOKEN" \
     -d '{
       "title": "Mobile App",
       "description": "React Native mobile application",
       "technologies": ["React Native", "Firebase", "Redux"]
     }' | jq '.'
   ```

---

**Note**: Pastikan aplikasi berjalan sebelum menjalankan test commands ini! 