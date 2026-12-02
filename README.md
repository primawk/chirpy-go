# Chirpy 🚀

Chirpy is a robust, lightweight Twitter/X-style backend API written in Go. It supports user authentication with JWT, password hashing via Argon2, posting and listing chirps, admin metrics tracking, and webhook integration with Polka.

## Features

- **User Management**: Sign up, login, update user credentials, and token refresh.
- **Authentication**: Secure JWT-based authentication and API key validation.
- **Password Security**: Password hashing implemented using Argon2id.
- **Chirps API**: Create, list, retrieve, and delete chirps (with profane word cleaning).
- **Admin Metrics & Controls**: Track page/file server hits and reset database states (dev-only).
- **Webhooks**: Integration with Polka for user membership/red upgrades.

---

## Tech Stack

- **Language**: Go (Golang)
- **Database**: PostgreSQL with `database/sql` and `sqlc` for type-safe SQL queries
- **Authentication**: `golang-jwt/jwt/v5` & `github.com/alexedwards/argon2id`
- **Environment**: `godotenv` for environment variable loading

---

## Getting Started

### Prerequisites

- Go (v1.22+ recommended)
- PostgreSQL

### Installation

1. Clone the repository:

   ```bash
   git clone https://github.com/primawk/chirpy-go.git
   cd chirpy-go
   ```

2. Configure environment variables by creating a `.env` file in the root directory:

   ```env
   DB_URL=postgres://postgres:postgres@localhost:5432/chirpy?sslmode=disable
   PLATFORM=dev
   SECRET=your_jwt_secret_key_here
   POLKA_KEY=your_polka_webhook_api_key_here
   ```

3. Run database migrations and build/run the application:
   ```bash
   go build -o chirpy-go
   ./chirpy-go
   ```

---

## Running Tests

To run the unit tests across packages:

```bash
go test -v ./...
```

---

## License

Distributed under the MIT License. See `LICENSE` for more information.
