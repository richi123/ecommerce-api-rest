# E-commerce API — Build Walkthrough

## What Was Built

A fully functional **RESTful E-commerce API** built with:
- **Language**: Pure Go (standard library only — `net/http`)
- **Database**: SQLite via `github.com/mattn/go-sqlite3`
- **Integration Tests**: Python + Pytest

## Project Structure

```
Ecommerce/
├── main.go                          # Entry point, routing, middleware chain
├── go.mod / go.sum                  # Go module & dependencies
├── internal/
│   ├── middleware/middleware.go      # Logger + Recovery middleware
│   ├── database/db.go               # SQLite connection & schema migrations
│   └── handlers/
│       ├── handlers.go              # Shared Handler struct & JSON helpers
│       ├── users.go                 # User CRUD + Login
│       ├── products.go              # Product CRUD
│       └── orders.go                # Order creation (transactional) + status updates
└── tests/
    ├── requirements.txt             # pytest, requests
    └── integration_test.py          # Full Pytest integration suite
```

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/health` | Health check |
| GET | `/api/users` | List all users |
| POST | `/api/users` | Create user |
| GET | `/api/users/{id}` | Get user |
| PUT | `/api/users/{id}` | Update user |
| DELETE | `/api/users/{id}` | Delete user |
| POST | `/api/users/login` | Login |
| GET | `/api/products` | List all products |
| POST | `/api/products` | Create product |
| GET | `/api/products/{id}` | Get product |
| PUT | `/api/products/{id}` | Update product |
| DELETE | `/api/products/{id}` | Delete product |
| GET | `/api/orders` | List all orders |
| POST | `/api/orders` | Create order (transactional) |
| GET | `/api/orders/{id}` | Get order with items |
| PUT | `/api/orders/{id}` | Update order status |
| DELETE | `/api/orders/{id}` | Delete order |

## Key Design Decisions

- **Transactional orders**: Order creation validates stock, calculates total, deducts inventory — all atomically in a single DB transaction
- **Middleware chain**: `Recovery → Logger → Router` — panics are caught before they reach the logger
- **Foreign keys enabled**: SQLite started with `?_foreign_keys=on`

## Running the Server

```powershell
# Run the API server
go run main.go
```

## Running Integration Tests

```powershell
# In a separate terminal, with the server running on :8080
cd tests
pip install -r requirements.txt
pytest integration_test.py -v
```

## Verification

- `go build ./...` ✅ — compiled cleanly with no errors
- All 17 integration tests cover: health, user CRUD, login, product CRUD, order creation, stock validation, status updates
