# ⚡ go-commerce-engine

![Go](https://img.shields.io/badge/Go-1.27.5-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-336791?style=for-the-badge&logo=postgresql&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?style=for-the-badge&logo=docker&logoColor=white)
![pgx](https://img.shields.io/badge/Driver-pgx%2Fv5-1F425F?style=for-the-badge)

> **go-commerce-engine** is a high-concurrency e-commerce backend built with **Go (`net/http`)** and **PostgreSQL 16**, featuring `pgxpool` connection pooling, flexible `JSONB` product attributes, database-level constraints, and Dockerized local infrastructure.

---

## 🏗️ System Architecture

```mermaid
flowchart LR
    Client["Client (curl / REST)"] -->|HTTP :8080| Router["net/http Router\n(cmd/api/main.go)"]
    Router --> Handlers["HTTP Handlers\n(internal/handlers)"]
    Handlers <--> DTO["DTOs\n(internal/dto)"]
    Handlers -->|Context Timeout 3-5s| Pool["pgxpool\nConnection Pool"]
    Pool -->|TCP :5432| DB[("PostgreSQL 16\nDocker Container")]

    subgraph DBTables["PostgreSQL Schema (001_init.sql)"]
        Users["users\n(ENUM user_role)"]
        Productions["productions\n(JSONB features, CHECK)"]
        Orders["orders\n(FKs, amount > 0)"]
    end

    DB --- DBTables
```

---

## ✨ Features

### Currently Implemented
- **Standard Library HTTP Router (`net/http`):** Method-based routing (`POST /users`, `GET /users`, `POST /login`, `GET /productions`) with per-request context timeouts.
- **High-Performance PostgreSQL Pool:** Powered by `github.com/jackc/pgx/v5/pgxpool` for efficient database connection reuse.
- **Flexible Product Catalog (`JSONB`):** Products store arbitrary, category-specific metadata in PostgreSQL `JSONB` (e.g., GPU VRAM/outputs, TV resolution/panel, keyboard layout/switches).
- **Database-Level Integrity:** `CHECK` constraints (`price >= 0`, `stock >= 0`, `amount > 0`), `user_role` ENUM (`customer`, `warehouse_operator`, `admin`), and structured PostgreSQL error handling (`23505` conflict, `23502` missing fields).
- **Dockerized Database & Auto-Seeding:** One-command PostgreSQL 16 setup via `docker-compose.yml` with automatic schema creation and seed data (`migrations/001_init.sql`).

### Roadmap / In Progress
- [ ] **Atomic Order Processing:** Pessimistic locking (`SELECT ... FOR UPDATE`) inside database transactions for race-free stock deduction.
- [ ] **JWT Authentication & RBAC:** Replace `user_id` in order payloads with JWT-verified user context and role guards.
- [ ] **GIN Indexing on `JSONB`:** Fast attribute-based product filtering.
- [ ] **iyzico Sandbox Integration:** Payment gateway flow for checkout.

---

## 📁 Project Structure

```text
go-commerce-engine/
├── cmd/
│   └── api/
│       └── main.go              # Application entrypoint, DB pool & HTTP routes
├── internal/
│   ├── dto/
│   │   └── dto.go               # Request/Response structs (Users, Login, Productions, Orders)
│   └── handlers/
│       └── handlers.go          # HTTP handlers & PostgreSQL error mapping
├── migrations/
│   └── 001_init.sql             # Schema (ENUM, tables, constraints) & seed data
├── assets/
│   ├── logo.svg                 # Project logo
│   └── screenshots/             # API curl outputs & dev environment
├── docker-compose.yml           # PostgreSQL 16 Alpine container + healthcheck
├── .env.example                 # Environment variable template
├── go.mod
└── go.sum
```

---

## 🚀 Quick Start

### 1. Start PostgreSQL with Docker
```bash
docker compose up -d
```
This starts `shopping_api_project_1` (`postgres:16-alpine`) on port `5432` and automatically runs `migrations/001_init.sql`.

### 2. Configure Environment Variables
```bash
cp .env.example .env
```
Default `.env`:
```env
DATABASE_URL=postgres://user:12345@localhost:5432/shopping_api?sslmode=disable
```

### 3. Run the API Server
```bash
go run ./cmd/api
```
The server starts listening on `http://localhost:8080`.

---

## 📡 API Endpoints

| Method | Endpoint | Description | Status Codes |
| :--- | :--- | :--- | :--- |
| `POST` | `/users` | Register a new user (`customer` by default) | `201`, `400`, `409`, `500` |
| `GET` | `/users` | List all registered users | `200`, `500` |
| `POST` | `/login` | Authenticate user by email & password | `200`, `400`, `401`, `500` |
| `GET` | `/productions` | List all products with `JSONB` features | `200`, `500` |

### Example Requests

**List Products (`GET /productions`):**
```bash
curl http://localhost:8080/productions | jq
```

**Create User (`POST /users`):**
```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Ali","email":"ali@mail.com","password":"12345"}'
```

**Login (`POST /login`):**
```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"email":"sinem@mail.com","password":"123456"}'
```

---

## 📸 API Output Screenshots

<details>
<summary><strong>1. Product Catalog with JSONB Features (<code>GET /productions</code>)</strong></summary>
<br/>
<img src="assets/screenshots/curl1.png" alt="GET /productions output" />
</details>

<details>
<summary><strong>2. Product Stock Projection (<code>jq '.[] | {id, name, stock}'</code>)</strong></summary>
<br/>
<img src="assets/screenshots/curl3.png" alt="Product stock query" />
</details>

<details>
<summary><strong>3. User Registration &amp; Duplicate Email Handling (<code>POST /users</code> → 201 / 409)</strong></summary>
<br/>
<img src="assets/screenshots/curl5.png" alt="POST /users 201 and 409 conflict" />
</details>

---

## 💻 Development Environment

Built and tested on **CachyOS Linux (Arch-based)** with Hyprland, Kitty, Go `1.27.5`, and Dockerized PostgreSQL 16.

<details>
<summary><strong>System Specs (<code>fastfetch</code>)</strong></summary>
<br/>
<img src="assets/screenshots/Os.png" alt="Development Environment fastfetch" />
</details>
