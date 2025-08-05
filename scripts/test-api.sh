#!/bin/bash

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

BASE_URL="http://localhost:8080"

echo -e "${YELLOW}🧪 Testing Portfolio API${NC}"
echo "================================"

# Test health check
echo -e "\n${YELLOW}1. Testing Health Check${NC}"
curl -s "$BASE_URL/health" | jq '.'

# Test register user
echo -e "\n${YELLOW}2. Testing User Registration${NC}"
REGISTER_RESPONSE=$(curl -s -X POST "$BASE_URL/api/auth/register" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123"
  }')
echo $REGISTER_RESPONSE | jq '.'

# Test login
echo -e "\n${YELLOW}3. Testing User Login${NC}"
LOGIN_RESPONSE=$(curl -s -X POST "$BASE_URL/api/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "password123"
  }')
echo $LOGIN_RESPONSE | jq '.'

# Extract token from login response
TOKEN=$(echo $LOGIN_RESPONSE | jq -r '.token')

if [ "$TOKEN" != "null" ] && [ "$TOKEN" != "" ]; then
    echo -e "\n${GREEN}✅ Login successful, token obtained${NC}"
    
    # Test create portfolio
    echo -e "\n${YELLOW}4. Testing Create Portfolio${NC}"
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
    
    # Test get all portfolios
    echo -e "\n${YELLOW}5. Testing Get All Portfolios${NC}"
    curl -s "$BASE_URL/api/portfolio" | jq '.'
    
    # Test create blog
    echo -e "\n${YELLOW}6. Testing Create Blog${NC}"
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
    
    # Test get all blogs
    echo -e "\n${YELLOW}7. Testing Get All Blogs${NC}"
    curl -s "$BASE_URL/api/blog" | jq '.'
    
    # Test get published blogs
    echo -e "\n${YELLOW}8. Testing Get Published Blogs${NC}"
    curl -s "$BASE_URL/api/blog/published" | jq '.'
    
else
    echo -e "\n${RED}❌ Login failed, cannot proceed with authenticated tests${NC}"
fi

echo -e "\n${GREEN}✅ API testing completed!${NC}" 