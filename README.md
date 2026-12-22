<div align="center">
  <img src="assets/logo.svg" alt="go-commerce-engine logo" width="160" />
  <h1>go-commerce-engine</h1>
</div>

![Go](https://img.shields.io/badge/Go-1.27.5-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-336791?style=for-the-badge&logo=postgresql&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?style=for-the-badge&logo=docker&logoColor=white)
![pgx](https://img.shields.io/badge/Driver-pgx%2Fv5-1F425F?style=for-the-badge)

> **go-commerce-engine** is a work-in-progress e-commerce backend built with **Go (`net/http`)** and **Dockerized PostgreSQL 16**. Currently, only user registration/login, product listing with `JSONB` attributes, and database schema setup are implemented; pessimistic locking, order transactions, and payment integration are not implemented yet.

---

## Implemented

- `POST /users` — register (`201`, `409`, `400`)
- `GET /users` — list (dev-only — password hashing & JWT pending)
- `POST /login` — email + password check (dev-only — password hashing & JWT pending)
- `GET /products` — JSONB features, stock
- Docker + PostgreSQL 16 setup

## In Progress / Roadmap

- [ ] `POST /orders` — atomic stock deduction
- [ ] `FOR UPDATE` / `SKIP LOCKED` — pessimistic locking
- [ ] Password hashing (`bcrypt`) & JWT authentication + RBAC
- [ ] GIN index on JSONB
- [ ] `vegeta` load tests
- [ ] iyzico Sandbox integration

---

## Project Structure

```text
go-commerce-engine/
├── cmd/
│   └── api/
│       └── main.go              # Application entrypoint, DB pool & HTTP routes
├── internal/
│   ├── dto/
│   │   └── dto.go               # Request/Response structs (Users, Login, Products, Orders)
│   └── handlers/
│       └── handlers.go          # HTTP handlers & PostgreSQL error mapping
├── migrations/
│   └── 001_init.sql             # Schema (ENUM, tables, constraints) & seed data
├── assets/
│   ├── logo.svg                 # Project logo
│   └── screenshots/             # API curl outputs
├── docker-compose.yml           # PostgreSQL 16 Alpine container + healthcheck
├── .env.example                 # Environment variable template
├── go.mod
└── go.sum
```

---

## Quick Start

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

## API Endpoints

| Method | Endpoint | Description | Status Codes |
| :--- | :--- | :--- | :--- |
| `POST` | `/users` | Register a new user (`customer` by default) | `201`, `400`, `409`, `500` |
| `GET` | `/users` | List all registered users | `200`, `500` |
| `POST` | `/login` | Authenticate user by email & password | `200`, `400`, `401`, `500` |
| `GET` | `/products` | List all products with `JSONB` features | `200`, `500` |

### Example Requests

**List Products (`GET /products`):**
```bash
curl http://localhost:8080/products | jq
```

**Create User (`POST /users`):**
```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Ali","email":"ali@mail.com","password":"12345"}'
```

**Login (`POST /login`)** *(seed user from `migrations/001_init.sql`):*
```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"email":"sinem@mail.com","password":"123456"}'
```

---

## API Output Screenshots

<details>
<summary><strong>1. Product Catalog with JSONB Features (<code>GET /products</code>)</strong></summary>
<br/>
<img src="assets/screenshots/curl1.png" alt="GET /products output" />
</details>

<details>
<summary><strong>2. Product Stock Projection (<code>jq '.[] | {id, name, stock}'</code>)</strong></summary>
<br/>
<img src="assets/screenshots/curl3.png" alt="Product stock query" />
</details>

<details>
<summary><strong>3. User Registration &amp; Duplicate Email Handling (<code>POST /users</code> -> 201 / 409)</strong></summary>
<br/>
<img src="assets/screenshots/curl5.png" alt="POST /users 201 and 409 conflict" />
</details>

---

## Development Environment

Tested on CachyOS Linux, Go 1.27.5, Docker, and PostgreSQL 16.
