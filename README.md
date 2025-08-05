# Portfolio API - Adzi Bilal

API backend untuk website portofolio "Adzi Bilal" yang dibangun menggunakan Golang dan GORM.

## 🚀 Fitur

- **Management Portfolio**: CRUD untuk mengelola proyek-proyek portofolio
- **Management Blog**: CRUD untuk mengelola artikel blog
- **Authentication**: Sistem autentikasi sederhana untuk admin panel

## 🛠️ Teknologi

- **Language**: Go (Golang)
- **ORM**: GORM
- **Database**: MySQL/PostgreSQL (sesuai konfigurasi)
- **Framework**: Gin (asumsi berdasarkan struktur umum Go API)

## 📋 Prerequisites

Sebelum menjalankan proyek ini, pastikan Anda telah menginstall:

- Go 1.19 atau versi yang lebih baru
- MySQL atau PostgreSQL
- Git

## 🔧 Instalasi

1. **Clone repository**
   ```bash
   git clone <repository-url>
   cd portfolio-api
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Setup environment variables**
   ```bash
   cp env.example .env
   # Edit file .env sesuai dengan konfigurasi Anda
   ```

4. **Run migrations**
   ```bash
   go run cmd/migrate/main.go
   ```

5. **Jalankan aplikasi**
   ```bash
   go run cmd/main.go
   ```

   Atau gunakan Makefile:
   ```bash
   make run
   ```

## 🔗 API Endpoints

### Authentication
- `POST /api/auth/login` - Login admin
- `POST /api/auth/logout` - Logout admin
- `GET /api/auth/profile` - Get profile admin

### Portfolio Management
- `GET /api/portfolio` - Get semua portfolio
- `GET /api/portfolio/:id` - Get portfolio by ID
- `POST /api/portfolio` - Create portfolio baru
- `PUT /api/portfolio/:id` - Update portfolio
- `DELETE /api/portfolio/:id` - Delete portfolio

### Blog Management
- `GET /api/blog` - Get semua artikel blog
- `GET /api/blog/:id` - Get artikel blog by ID
- `POST /api/blog` - Create artikel blog baru
- `PUT /api/blog/:id` - Update artikel blog
- `DELETE /api/blog/:id` - Delete artikel blog

## 🗄️ Database Schema

### Portfolio
```sql
CREATE TABLE portfolios (
    id INT PRIMARY KEY AUTO_INCREMENT,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    image_url VARCHAR(255),
    project_url VARCHAR(255),
    github_url VARCHAR(255),
    technologies JSON,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
```

### Blog
```sql
CREATE TABLE blogs (
    id INT PRIMARY KEY AUTO_INCREMENT,
    title VARCHAR(255) NOT NULL,
    content TEXT NOT NULL,
    excerpt VARCHAR(500),
    image_url VARCHAR(255),
    slug VARCHAR(255) UNIQUE,
    status ENUM('draft', 'published') DEFAULT 'draft',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
```

### Users (Admin)
```sql
CREATE TABLE users (
    id INT PRIMARY KEY AUTO_INCREMENT,
    username VARCHAR(100) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
```

## 🔐 Environment Variables

Buat file `.env` dengan konfigurasi berikut:

```env
# Database Configuration
DATABASE_URL=postgresql://neondb_owner:npg_NLpkS0vE6HnQ@ep-billowing-violet-a1jq28yn-pooler.ap-southeast-1.aws.neon.tech/neondb?sslmode=require&channel_binding=require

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

## 📁 Struktur Proyek

```
portfolio-api/
├── cmd/
│   ├── main.go
│   └── migrate/
├── internal/
│   ├── config/
│   ├── controllers/
│   ├── middleware/
│   ├── models/
│   ├── repositories/
│   ├── routes/
│   └── services/
├── pkg/
│   ├── database/
│   ├── utils/
│   └── auth/
├── migrations/
├── docs/
├── go.mod
├── go.sum
├── .env.example
└── README.md
```

## 🧪 Testing

```bash
# Run semua test
go test ./...

# Run test dengan coverage
go test -cover ./...

# Run test specific package
go test ./internal/controllers
```

## 📦 Build

```bash
# Build untuk development
go build -o bin/portfolio-api cmd/main.go

# Build untuk production
GOOS=linux GOARCH=amd64 go build -o bin/portfolio-api cmd/main.go
```

## 🐳 Docker

```bash
# Build image
docker build -t portfolio-api .

# Run container
docker run -p 8080:8080 portfolio-api
```

## 📝 Contributing

1. Fork proyek ini
2. Buat branch fitur baru (`git checkout -b feature/AmazingFeature`)
3. Commit perubahan Anda (`git commit -m 'Add some AmazingFeature'`)
4. Push ke branch (`git push origin feature/AmazingFeature`)
5. Buka Pull Request

## 📄 License

Proyek ini dilisensikan di bawah MIT License - lihat file [LICENSE](LICENSE) untuk detail.

## 👨‍💻 Author

**Adzi Bilal**
- Website: [https://adzibilal.com](https://adzibilal.com)
- Email: [adzibilal02@gmail.com]
- LinkedIn: [https://www.linkedin.com/in/adzibilal/]

## 🙏 Acknowledgments

- [Gin Web Framework](https://github.com/gin-gonic/gin)
- [GORM](https://gorm.io/)
- [Go](https://golang.org/)

## 💬 Support

Jika Anda memiliki pertanyaan atau masalah, silakan buat issue di repository ini atau hubungi saya melalui email. 