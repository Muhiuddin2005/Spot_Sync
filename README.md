# SpotSync API

A high-performance RESTful parking management API built with Go (Echo v4), GORM, and PostgreSQL. SpotSync handles user authentication, parking zone management, and real-time reservation booking with protection against race conditions using database-level row locking.

## Tech Stack

| Layer | Technology |
|---|---|
| Framework | [Echo v4](https://echo.labstack.com/) |
| ORM | [GORM](https://gorm.io/) + PostgreSQL driver |
| Auth | JWT (HS256) via `golang-jwt/jwt/v5` |
| Hashing | `golang.org/x/crypto/bcrypt` |
| Validation | `go-playground/validator/v10` |
| Config | `joho/godotenv` |

## Architecture

The project follows a clean, layered architecture:

```
spotsync-api/
├── models/       # GORM entity definitions
├── dto/          # Request/Response data transfer objects
├── repository/   # Database access layer (GORM queries)
├── service/      # Business logic layer
├── handler/      # HTTP handler layer (Echo routes)
├── main.go       # Entry point, DI wiring, server start
└── .env.example  # Environment variable template
```

## Getting Started

### Prerequisites
- Go 1.21+
- PostgreSQL 14+

### Setup

```bash
# 1. Clone the repository
git clone <your-repo-url>
cd spotsync-api

# 2. Create the database
psql -U postgres -c "CREATE DATABASE spotsync;"

# 3. Copy and fill in your environment variables
cp .env.example .env

# 4. Install dependencies
go mod tidy

# 5. Run the server
go run main.go
```

Server starts at `http://localhost:8080`.

## API Endpoints

### Auth
| Method | Endpoint | Access |
|---|---|---|
| POST | `/api/v1/auth/register` | Public |
| POST | `/api/v1/auth/login` | Public |

### Parking Zones
| Method | Endpoint | Access |
|---|---|---|
| GET | `/api/v1/zones` | Public |
| GET | `/api/v1/zones/:id` | Public |
| POST | `/api/v1/zones` | Admin only |

### Reservations
| Method | Endpoint | Access |
|---|---|---|
| POST | `/api/v1/reservations` | Authenticated |
| GET | `/api/v1/reservations/my-reservations` | Authenticated |
| DELETE | `/api/v1/reservations/:id` | Owner or Admin |
| GET | `/api/v1/reservations` | Admin only |

## Key Design Decisions

- **Race Condition Prevention**: Reservation creation uses a GORM database transaction with `SELECT ... FOR UPDATE` row-level locking, ensuring no two requests can double-book the last available parking spot simultaneously.
- **Centralized Error Handling**: All errors flow through a single `CustomHTTPErrorHandler` so the API always returns a consistent `{ success, message, errors }` JSON shape.
- **Layered Middleware**: `AuthMiddleware` validates JWT tokens and injects user claims into context. `AdminMiddleware` enforces role-based access and must be chained after auth.

## Health Check

```
GET /health
```
