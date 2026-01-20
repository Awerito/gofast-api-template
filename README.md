# GoFast

A Go API template inspired by FastAPI, featuring JWT authentication with OAuth2 password flow and scope-based authorization.

## Features

- **Gin** web framework
- **MongoDB** database
- **JWT** authentication with OAuth2 password flow
- **Scope-based** authorization
- **Swagger** documentation
- **Viper** configuration
- **Graceful shutdown**
- **Docker** ready

## Quick Start

```bash
# Copy environment file
cp sample.env .env

# Run with Docker
docker compose up -d

# Or run locally
go run ./cmd/api
```

Default admin credentials: `admin` / `admin`

## API Documentation

Swagger UI available at: `http://localhost:8080/docs/index.html`

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `ENV` | `dev` | Environment (dev/prod) |
| `MONGO_URI` | `mongodb://localhost:27017/gofast` | MongoDB connection string |
| `SECRET_KEY` | `change-me-in-production` | JWT signing key |
| `ACCESS_TOKEN_DURATION_MINUTES` | `30` | Token expiration time |
| `CORS_ORIGINS` | `http://localhost:5173` | Allowed CORS origins |
| `SERVER_PORT` | `8080` | Server port |

## Endpoints

| Method | Path | Scope | Description |
|--------|------|-------|-------------|
| `GET` | `/` | - | Health check |
| `POST` | `/token` | - | Login |
| `POST` | `/user/` | `user.create` | Create user |
| `GET` | `/user/:name` | `user.me` | Get user |
| `PUT` | `/user/:name` | `user.update` | Update user |
| `DELETE` | `/user/:name` | `user.delete` | Delete user |
| `GET` | `/users/` | `user.all` | List users |

## Project Structure

```
├── cmd/api/          # Application entrypoint
├── internal/
│   ├── auth/         # JWT and password utilities
│   ├── config/       # Configuration
│   ├── database/     # MongoDB connection
│   ├── handlers/     # HTTP handlers
│   ├── middleware/   # Auth and CORS middleware
│   ├── models/       # Data models
│   └── repository/   # Database operations
└── docs/             # Swagger documentation
```

## License

MIT
