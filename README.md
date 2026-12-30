# Salary Accounting

REST API for salary accounting built with Go, Fiber, PostgreSQL, Redis, JWT authentication, and WebSocket messaging.

## Requirements covered

- Go + Fiber web framework
- PostgreSQL connection through `.env`
- SQL migrations in `migrations`
- CRUD endpoints for departments, employees, projects, employee projects, accruals, and payments
- Pagination/search/filtering on list endpoints with `page`, `limit`, `search`, `department_id`, `type`, and `method`
- JSON requests/responses and correct HTTP status codes
- Versioned API under `/api/v1`
- Public auth routes and protected business routes
- Register/login/refresh with JWT access token and Redis-backed refresh token storage
- WebSocket endpoint for real-time client messages

## Run locally

1. Copy `.env.example` to `.env`. Set `DB_PASSWORD` and a separate random `JWT_SECRET` in `.env`.
2. Start PostgreSQL and Redis with `docker compose up -d`.
3. When PostgreSQL is ready, apply the `*.up.sql` files in `migrations` in numerical order.
4. Run:

```bash
go run ./cmd/server/main.go
```

## Public routes

- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `GET /api/v1/ws`

## Protected routes

Send `Authorization: Bearer <access_token>`.

- `/api/v1/departments`
- `/api/v1/employees`
- `/api/v1/projects`
- `/api/v1/employee-projects`
- `/api/v1/accruals`
- `/api/v1/payments`

Example list query:

```text
GET /api/v1/employees?page=1&limit=10&search=anna&department_id=2
```
