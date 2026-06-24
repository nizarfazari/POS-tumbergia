# Admin POS Backend

Go backend API for the Admin POS dashboard. Provides RESTful endpoints for authentication, menu management, transactions, reporting, table management, cash management, and system settings.

## Tech Stack

- **Language:** Go 1.25+
- **Web Framework:** [Gin](https://github.com/gin-gonic/gin)
- **ORM:** [GORM](https://gorm.io/) with MySQL driver
- **Database:** MySQL
- **Auth:** JWT (JSON Web Tokens)
- **Password Hashing:** bcrypt

## Project Structure

```
backend/
├── cmd/server/
│   └── main.go              # Application entry point
├── config/
│   └── config.go            # Environment configuration
├── internal/
│   ├── database/
│   │   └── database.go      # GORM MySQL connection & migration
│   ├── models/
│   │   ├── user.go
│   │   ├── category.go
│   │   ├── menu_item.go
│   │   ├── transaction.go
│   │   ├── table.go
│   │   ├── cash_record.go
│   │   └── setting.go
│   ├── services/
│   │   ├── auth_service.go
│   │   ├── menu_service.go
│   │   ├── category_service.go
│   │   ├── transaction_service.go
│   │   ├── report_service.go
│   │   ├── table_service.go
│   │   ├── cash_service.go
│   │   └── setting_service.go
│   ├── handlers/
│   │   ├── auth_handler.go
│   │   ├── menu_handler.go
│   │   ├── category_handler.go
│   │   ├── transaction_handler.go
│   │   ├── report_handler.go
│   │   ├── table_handler.go
│   │   ├── cash_handler.go
│   │   └── setting_handler.go
│   ├── middleware/
│   │   └── middleware.go    # JWT auth & CORS
│   ├── routes/
│   │   └── routes.go        # Route definitions
│   └── utils/
│       ├── auth.go          # JWT & password helpers
│       └── response.go      # JSON response helpers
├── go.mod
└── README.md
```

## Prerequisites

- **Go:** 1.25.0+
- **MySQL:** 8.0+
- **Database:** Create a MySQL database (e.g., `pos_db`)

## Environment Variables

Create a `.env` file in the backend root:

```env
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_password
DB_NAME=pos_db
JWT_SECRET=your-super-secret-jwt-key-change-in-production
SERVER_PORT=8080
```

## Setup

```sh
# Install dependencies
make tidy

# Run the server in development mode
make dev

# Or build and run the binary
make run
```

## Makefile Commands

| Command | Description |
|---------|-------------|
| `make dev` | Run the server with `go run` (development) |
| `make build` | Build the binary |
| `make run` | Build and run the binary |
| `make tidy` | Download and verify dependencies |
| `make test` | Run all tests |
| `make vet` | Run `go vet` for static analysis |
| `make clean` | Remove build artifacts |
| `make fmt` | Format Go code |
| `make check` | Full check (tidy + vet + build) |
| `make air` | Run with auto-restart (requires [air](https://github.com/air-verse/air)) |
| `make help` | Show all available commands |

## API Endpoints

### Auth (Public)
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/auth/register` | Register new user |
| POST | `/api/auth/login` | Login and get JWT token |

### Auth (Protected)
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/auth/me` | Get current user |

### Menu
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/menu` | List all menu items |
| GET | `/api/menu/:id` | Get single menu item |
| POST | `/api/menu` | Create menu item |
| PUT | `/api/menu/:id` | Update menu item |
| DELETE | `/api/menu/:id` | Delete menu item |

### Categories
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/categories` | List all categories |
| POST | `/api/categories` | Create category |
| DELETE | `/api/categories/:id` | Delete category |

### Transactions
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/transactions` | List all transactions |
| GET | `/api/transactions/today` | List today's transactions |
| GET | `/api/transactions/:id` | Get single transaction |
| POST | `/api/transactions` | Create transaction |

### Reports
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/reports/dashboard` | Today's dashboard stats |
| GET | `/api/reports/sales` | Today's sales by item |
| GET | `/api/reports/best-sellers?period=today|week|month` | Best sellers |
| GET | `/api/reports/payment-breakdown?period=today|week|month` | Payment breakdown |

### Tables
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/tables` | List all tables |
| GET | `/api/tables/:id` | Get single table |
| POST | `/api/tables` | Create table |
| PUT | `/api/tables/:id` | Update table |
| DELETE | `/api/tables/:id` | Delete table |

### Cash Management
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/cash/today` | Get today's cash record |
| POST | `/api/cash/opening` | Set opening cash |
| POST | `/api/cash/actual` | Set actual cash counted |
| POST | `/api/cash/closing` | Close day with closing cash |

### Settings
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/settings` | List all settings |
| GET | `/api/settings/:key` | Get single setting |
| POST | `/api/settings` | Create/update setting |
| DELETE | `/api/settings/:key` | Delete setting |

### Health
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |

## Authentication

All protected endpoints require a `Bearer` token in the `Authorization` header:

```
Authorization: Bearer <jwt_token>
```

Obtain the token from the `/api/auth/login` endpoint.

## Context Usage

All database operations and service calls accept `context.Context` as the first parameter. This enables:
- Request timeouts
- Graceful shutdown
- Cancellation propagation

Example:
```go
func (s *MenuService) GetAll(ctx context.Context) ([]models.MenuItem, error) {
    var items []models.MenuItem
    if err := database.DB.WithContext(ctx).Find(&items).Error; err != nil {
        return nil, err
    }
    return items, nil
}
```

## Seeded Data

On first run, the server automatically seeds:
- **Categories:** Main Course, Appetizers, Desserts, Beverages
- **Tables:** T-01 through T-12 with sample statuses
- **Settings:** Default system settings (restaurant name, currency, etc.)

## Development

```sh
# Run server in development mode
make dev

# Build binary
make build

# Run built binary
make run

# Run with auto-restart (requires air)
make air
```

## License

[Specify your license here]
