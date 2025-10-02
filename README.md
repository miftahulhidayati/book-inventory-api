# Book Inventory API - PostgreSQL Version

API untuk manajemen inventarisasi dan peminjaman buku menggunakan Go, Fiber, dan PostgreSQL.

## 📋 Prerequisites

- Go 1.19+
- PostgreSQL 12+
- Git

## 🛠️ Setup Database

### 1. Install PostgreSQL

**MacOS:**
```bash
brew install postgresql
brew services start postgresql
```

**Ubuntu/Debian:**
```bash
sudo apt-get install postgresql postgresql-contrib
sudo systemctl start postgresql
sudo systemctl enable postgresql
```

**Windows:**
Download dari [postgresql.org](https://www.postgresql.org/download/windows/)

### 2. Create Database

```bash
# Login as postgres user
sudo -u postgres psql

# Create database
CREATE DATABASE book_inventory;

# Create user (optional)
CREATE USER bookapi WITH ENCRYPTED PASSWORD 'your_password';
GRANT ALL PRIVILEGES ON DATABASE book_inventory TO bookapi;

# Exit
\q
```

### 3. Configure Environment Variables

Copy file `.env.example` ke `.env` dan sesuaikan kredensial:

```bash
cp .env.example .env
```

Edit file `.env`:
```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres        # atau 'bookapi' jika membuat user baru
DB_PASSWORD=your_password_here
DB_NAME=book_inventory
DB_SSLMODE=disable
```

## 🚀 Run Application

```bash
# Install dependencies
go mod tidy

# Run application
go run main.go
```

Application akan berjalan di `http://localhost:8080`

## 📊 Database Tables

GORM akan otomatis membuat tabel:

- `books` - Data buku
- `loans` - Data peminjaman

## 🔗 API Endpoints

| Method | URL | Description |
|--------|-----|-------------|
| `POST` | `/api/books` | Create new book |
| `GET` | `/api/books` | Get all books |
| `GET` | `/api/books/:id` | Get book by ID |
| `POST` | `/api/loans` | Create new loan |
| `GET` | `/api/loans` | Get all loans |
| `GET` | `/api/loans/:id` | Get loan by ID |

## 📝 Sample API Calls

### Create Book
```bash
curl -X POST http://localhost:8080/api/books \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Clean Code",
    "pub_year": 2008,
    "author": "Robert C. Martin"
  }'
```

### Create Loan
```bash
curl -X POST http://localhost:8080/api/loans \
  -H "Content-Type: application/json" \
  -d '{
    "book_id": 1,
    "borrower_name": "John Doe"
  }'
```

## 🏗️ Architecture

Project menggunakan Clean Architecture:

```
├── api/
│   ├── handlers/     # HTTP Handlers (Controllers)
│   └── routes/       # Route Configuration
├── pkg/
│   ├── entities/     # Domain Models (GORM Models)
│   ├── database/     # Database Configuration
│   ├── book/         # Book Business Logic
│   └── loan/         # Loan Business Logic
└── main.go          # Application Entry Point
```

## 🔄 Migration

GORM AutoMigrate akan otomatis membuat/update tabel saat aplikasi start.

## 📚 Features

- ✅ PostgreSQL Database
- ✅ GORM ORM
- ✅ Auto Migration
- ✅ Foreign Key Relationships
- ✅ Environment Configuration
- ✅ Clean Architecture
- ✅ Error Handling
- ✅ Validation