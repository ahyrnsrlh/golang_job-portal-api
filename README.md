# Job Application Management API

A production-ready, clean-architecture RESTful API built with **Go**, **Gin**, **GORM**, and **MySQL**. Designed following idiomatic Go patterns, layered architecture, and strict security best practices.

---

## 🚀 Tech Stack

- **Language & Server:** Go (Golang) + Gin Web Framework
- **ORM & Database:** GORM + MySQL
- **Auth & Security:** JWT (golang-jwt/v5) + bcrypt password hashing
- **Validation:** go-playground/validator
- **Configuration:** Environment-driven (`godotenv`)
- **Logging:** Structured logging via standard `log/slog`

---

## 🏗️ Architecture

Layered architecture with explicit Dependency Injection and clean separation of concerns:

```text
HTTP Request ──► Middleware (Logger, CORS, Auth)
              └──► Handler (HTTP parsing & DTO validation)
                └──► Service (Business logic & transaction rules)
                  └──► Repository (Database queries via GORM)
                    └──► MySQL Database
```

### Directory Structure

```text
├── cmd/server/          # Application entrypoint & graceful shutdown
├── config/              # Environment config loader
├── internal/
│   ├── database/        # MySQL connection & GORM AutoMigrate
│   ├── dto/             # Request/Response DTOs & Validation helper
│   ├── handler/         # HTTP handlers (Controller layer)
│   ├── middleware/      # Auth (JWT), Role, Logger, and CORS middleware
│   ├── model/           # GORM database entities
│   ├── repository/      # Database access interfaces & implementations
│   ├── response/        # Standardized JSON response envelope
│   └── service/         # Business logic layer
└── routes/              # Routing setup & Dependency Injection root
```

---

## ⚙️ Getting Started

### 1. Prerequisites
- **Go** (v1.22+ or v1.26+)
- **MySQL** Server (e.g., via Laragon, XAMPP, or Docker)

### 2. Setup Environment
Clone the repository and copy the environment template:
```bash
cp .env.example .env
```

Ensure MySQL has the database created:
```sql
CREATE DATABASE IF NOT EXISTS job_application_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

Update your `.env` if necessary:
```env
APP_ENV=development
APP_PORT=8080

JWT_SECRET=your-super-secret-jwt-key-change-this-in-production
JWT_EXPIRY_HOURS=24

DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=
DB_NAME=job_application_db
```

### 3. Run Application
```bash
# Download dependencies
go mod tidy

# Run server
go run ./cmd/server
```
*The database tables will automatically be migrated upon startup.*

---

## 📡 API Endpoints

**Base URL:** `http://localhost:8080/api/v1`

### 🟢 Public Endpoints
| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/health` | Server health check & runtime info |
| `POST` | `/auth/register` | Register a new user |
| `POST` | `/auth/login` | Authenticate user & receive JWT token |

### 🔒 Protected Endpoints (`Authorization: Bearer <token>`)
| Method | Endpoint | Access | Description |
|---|---|---|---|
| `GET` | `/auth/me` | Authenticated | Get current logged-in user profile |
| `GET` | `/companies` | Public | List companies |
| `POST` | `/companies` | Admin | Create company |
| `GET` | `/jobs` | Public | List job postings (with filter/search) |
| `POST` | `/jobs` | Admin | Create job posting |
| `POST` | `/applications` | User | Apply for a job |
| `GET` | `/applications` | Authenticated | View applications |
| `POST` | `/applications/:id/interviews` | Admin | Schedule an interview |

---

## 📦 Standard API Response Envelope

### Success Response (`200 OK` / `201 Created`)
```json
{
  "success": true,
  "message": "Operation description",
  "data": {}
}
```

### Error Response (`4xx` / `5xx`)
```json
{
  "success": false,
  "message": "Error description",
  "errors": [] // Optional validation details
}
```

---

## 🔒 Security & Best Practices Implemented

- **Password Hashing:** Passwords hashed with `bcrypt` (Cost factor 12).
- **Safe Serialization:** Passwords excluded from JSON serialization (`json:"-"` and DTO mapping).
- **JWT Security:** Validated signing method prevents algorithm confusion attacks.
- **Graceful Shutdown:** Handles `SIGINT`/`SIGTERM` to safely terminate pending requests.
- **Database Integrity:** Foreign key constraints, cascade rules, and composite indexes enforced at DB level.
