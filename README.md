# 🚀 High-Performance Go REST API

[![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://golang.org/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15+-316192?style=for-the-badge&logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Architecture](https://img.shields.io/badge/Architecture-Standard_Layout-blue?style=for-the-badge)]()

> A robust, highly concurrent RESTful web server built entirely in Go using the standard `net/http` library. Features a clean architectural layout, goroutine-driven background processing, and secure PostgreSQL integration.

## 🏗️ Architecture & Design Patterns

This project adheres strictly to the **[Standard Go Project Layout](https://github.com/golang-standards/project-layout)**, ensuring code is scalable, maintainable, and decoupled.

```text
go_http_server/
├── cmd/
│   └── api/
│       └── main.go              # Application entry point and Server initialization
├── internal/
│   ├── database/
│   │   └── db.go                # PostgreSQL connection pooling and setup
│   ├── handlers/
│   │   └── user_handler.go      # HTTP request handlers (CRUD logic & Goroutines)
│   └── models/
│       └── user.go              # Struct definitions and JSON mappings
├── go.mod                       # Dependency management
└── README.md                    # Documentation
```

## 🌟 Key Technical Features

1. **Standard Library Routing:** Utilizes Go's native `net/http.ServeMux` for lightweight, zero-dependency routing.
2. **Concurrent Goroutines:** Demonstrates Go's concurrency model by offloading heavy tasks (like simulating sending welcome emails) to background goroutines during the HTTP request lifecycle, ensuring sub-millisecond API response times.
3. **Database/SQL Implementation:** Implements secure, parameterized CRUD operations against a PostgreSQL database using the standard `database/sql` package to prevent SQL injection.
4. **Structured JSON Responses:** Implements strict JSON serialization/deserialization for seamless frontend-backend communication.

## 🚀 Setup & Installation

### Prerequisites
- [Go 1.22+](https://golang.org/dl/)
- PostgreSQL Server running locally or via Docker.

### 1. Clone the Repository
```bash
git clone https://github.com/<YOUR_USERNAME>/go_http_server.git
cd go_http_server
```

### 2. Environment Setup
Create a `.env` file in the root directory (or simply export the variable):
```bash
export DATABASE_URL="host=localhost port=5432 user=postgres password=postgres dbname=go_server sslmode=disable"
```

### 3. Run the Server
```bash
go run cmd/api/main.go
```
*The server will automatically verify the database connection, create the necessary tables, and bind to port `8080`.*

---

## 📡 API Endpoints & Sample Usage

Here is exactly how the server interacts with a client in real-time, outputting perfectly structured JSON.

### 1. System Health Check
Verify the server and routing are active.
**Request:**
```bash
curl -X GET http://localhost:8080/health
```
**Response (200 OK):**
```json
{
  "status": "healthy"
}
```

### 2. Create a New User (POST)
Creates a user in the PostgreSQL database and triggers a background Goroutine to simulate sending a welcome email without blocking the HTTP response.
**Request:**
```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "Mudit",
    "last_name": "Sharma",
    "email": "mudit.sharma@example.com"
  }'
```
**Response (201 Created):**
```json
{
  "id": 1,
  "first_name": "Mudit",
  "last_name": "Sharma",
  "email": "mudit.sharma@example.com",
  "created_at": "2026-04-17T23:14:05.123Z"
}
```
*(Server Terminal Output simultaneously logs: `[Goroutine] Successfully sent welcome email to: mudit.sharma@example.com`)*

### 3. Retrieve All Users (GET)
Fetches all user records securely from the PostgreSQL database.
**Request:**
```bash
curl -X GET http://localhost:8080/users
```
**Response (200 OK):**
```json
[
  {
    "id": 1,
    "first_name": "Mudit",
    "last_name": "Sharma",
    "email": "mudit.sharma@example.com",
    "created_at": "2026-04-17T23:14:05.123Z"
  }
]
```

---
## 👨‍💻 Author
**[Your Name]**  
*Software Engineer (Backend Focus)*  
[LinkedIn Profile] • [Portfolio/Website]
