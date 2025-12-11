# 📚 Library Management System (Golang + Gin + PostgreSQL)

A lightweight, fast, and production-ready **Library Management System API** built using:

- **Golang**
- **Gin Web Framework**
- **PostgreSQL**
- **JWT Authentication**
- **Modular Project Structure**
- **Raw SQL + sql.DB**

This project implements key library operations: books, borrowers, categories, book copies, authentication, borrowing, returning, and loan tracking.

---

## 🚀 Features

### ✅ Authentication
- JWT login system  
- Protected routes via middleware  

### ✅ Books & Categories
- CRUD operations  
- Auto-generate book copies based on `total_copies`

### ✅ Borrowers
- CRUD operations  
- Loan history lookup

### ✅ Loans
- Borrow book (assign nearest available copy)
- Return book
- Prevent over-borrowing
- Track each physical copy's status

---

## 📁 Project Structure

```
.
├── go.mod
├── go.sum
├── main.go
└── service/
    ├── handler/          # Business logic
    ├── libhttp/          # HTTP handlers, middleware, routes
    ├── models/           # Structs
    └── repository/
        ├── db/           # Database + queries + schema
        └── repository.go # Interface contracts
```

---

## 🗄 Database Schema

### books
```
id, title, author, isbn, category_id, total_copies, created_at, updated_at
```

### book_copies
```
id, book_id, status
```

### borrowers
```
id, name, email, membership_no
```

### loans
```
id, book_copy_id, borrower_id, borrowed_at, due_at, returned_at, status
```

---

## 🔐 JWT Authentication

Header required for protected routes:

```
Authorization: Bearer <token>
```

Token payload:
```
{
  "email": "...",
  "id": user_id,
  "exp": <timestamp>
}
```

---

## 🔥 API Endpoints

### Authentication
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/register-user` | Register user |
| POST | `/login` | Login + JWT |

### Categories
| Method | Endpoint |
|--------|-----------|
| GET | `/categories` |
| POST | `/categories` |
| GET | `/categories/:id` |
| PUT | `/categories/:id` |
| DELETE | `/categories/:id` |

### Books
| Method | Endpoint |
|--------|-----------|
| GET | `/books` |
| POST | `/book` |
| GET | `/book/:id` |
| PUT | `/book/:id` |
| DELETE | `/book/:id` |

### Borrowers
| Method | Endpoint |
|--------|-----------|
| POST | `/borrower` |
| GET | `/borrowers` |
| PUT | `/borrower/:id` |
| DELETE | `/borrower/:id` |
| GET | `/borrowers/:id/loans` |

### Loans
| Method | Endpoint |
|--------|-----------|
| POST | `/loans/borrow` |
| POST | `/loans/return` |

---

## 🧪 Example Borrow

```
POST /loans/borrow
{
  "book_id": 1,
  "borrower_id": 3,
  "loan_days": 14
}
```

## 🧪 Example Return

```
POST /loans/return
{
  "loan_id": 7
}
```

---

## 🏁 Running the Project

### 1. Create Database

```
CREATE DATABASE library;
CREATE USER library_user WITH PASSWORD 'lib_user';
GRANT ALL PRIVILEGES ON DATABASE library TO library_user;
```

### 2. Start API

```
go run main.go
```

Server is available at:  
```
http://localhost:8080
```

---

## 🧱 Stack
- Go 1.22+
- Gin
- PostgreSQL
- JWT
- Raw SQL (no ORM)

---

