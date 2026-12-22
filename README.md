# Workout Tracker API

REST API for tracking workouts. Written in Go.

## Features

- User registration and login (JWT)
- Refresh token rotation
- Logout (token revocation)
- CRUD for workouts (only own)
- Input validation
- Structured logging (`slog`)
- Swagger documentation
- Unit tests
- Docker (PostgreSQL + API)
- CI/CD (GitHub Actions)

## Tech Stack
- Go 1.27.1
- PostgreSQL 16
- JWT (`golang-jwt`)
- `pgx/v5` (PostgreSQL driver)
- `validator/v10` (validation)
- `slog` (logging)
- `swaggo` (Swagger)
- Docker, Docker Compose
- REST Client (VS Code)

## Quick Start

1. Clone the repository:

```bash
git clone https://github.com/deathcore1998/workout-tracker.git
cd workout-tracker
```

2. Start PostgreSQL:
```bash
docker-compose up -d postgres
```
3. Apply migrations:
```bash
migrate -path migrations -database "postgres://workout:secret@localhost:5432/workout?sslmode=disable" up
```

4. Run the API with Docker:
```bash
docker-compose up -d --build
```

## API Endpoints

| Method | Path             | Description                             |  
|--------|------------------|-----------------------------------------|  
| POST   | `/register`      | Register a new user                     |  
| POST   | `/login`         | Login (returns access + refresh tokens) |  
| POST   | `/refresh`       | Rotate refresh token                    |  
| POST   | `/logout`        | Revoke refresh token                    |  
| GET    | `/profile`       | Get current user data (protected)       |  
| POST   | `/workouts`      | Create workout (protected)              |  
| GET    | `/workouts`      | List workouts (protected)               |  
| GET    | `/workouts/{id}` | Get workout by ID (protected)           |  
| PUT    | `/workouts/{id}` | Update workout (protected)              |  
| DELETE | `/workouts/{id}` | Delete workout (protected)              |  

## Example Requests

Register:
```
POST http://localhost:8080/register
Content-Type: application/json

{
  "email": "user@mail.com",
  "password": "password123",
  "name": "User"
}
```

Login:
```
POST http://localhost:8080/login
Content-Type: application/json

{
  "email": "user@mail.com",
  "password": "password123"
}
```

Response:
```
{
  "access_token": "eyJhbGciOiJIUzI1NiIs...",
  "refresh_token": "dGhpcyBpcyBhIHNlY3JldCByZWZyZXNoIHRva2Vu..."
}
```

Create workout:
```
POST http://localhost:8080/workouts
Authorization: Bearer <access_token>
Content-Type: application/json

{
  "name": "Chest",
  "date": "2026-11-03T10:00:00Z",
  "notes": "Heavy"
}
```

## Tests
go test ./...

## Project Structure
```
workout-tracker/
├── internal/
│   ├── auth/            # JWT (GenerateToken, ParseToken)
│   ├── config/          # Configuration
│   ├── database/        # PostgreSQL connection
│   ├── handlers/        # HTTP handlers
│   ├── logger/          # slog setup
│   ├── middleware/      # Auth, Logger
│   ├── models/          # Data models
│   ├── repositories/    # SQL queries
│   └── services/        # Business logic
├── migrations/          # SQL migrations
├── docs/                # Swagger docs
├── .github/workflows/   # CI/CD
├── docker-compose.yml
├── Dockerfile
├── main.go
└── api.http             # REST Client tests
```

## Swagger
Open:
http://localhost:8080/swagger/index.html
