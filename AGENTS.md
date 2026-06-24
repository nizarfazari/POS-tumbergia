# AGENTS.md — POS Tumbergia

Monorepo for a restaurant/café Point-of-Sale management system. Two packages: a **Go backend** (Gin + GORM + MySQL) and a **Vue 3 frontend** (Pinia + Tailwind CSS v4).

---

## Project Architecture (RTK Analysis)

```
POS-tumbergia/
├── backend/                 # Go API server (:8080)
│   ├── cmd/server/main.go   # Entry point, migration, seeder, graceful shutdown
│   ├── config/              # Env-based config (.env / OS env)
│   ├── internal/
│   │   ├── database/        # GORM connection, auto-migrate
│   │   ├── handlers/        # Gin HTTP handlers (thin — delegate to services)
│   │   ├── middleware/       # CORS, JWT auth middleware
│   │   ├── models/          # GORM models (User, MenuItem, Transaction, Table, etc.)
│   │   ├── routes/          # Route registration
│   │   ├── seeder/          # Idempotent seed data
│   │   ├── services/        # Business logic layer
│   │   └── utils/           # JWT, password hashing, response helpers, upload
│   ├── uploads/             # Static image uploads
│   └── .serena/             # Serena project config (Go LSP)
│
└── frontend/                # Vue 3 SPA (:5173 dev)
    ├── src/
    │   ├── api/             # Typed HTTP client modules (auth, menu, transaction, table, etc.)
    │   ├── components/      # Shared components (PageNavbar)
    │   ├── router/          # Vue Router with auth guards
    │   ├── stores/          # Pinia stores (pos, auth)
    │   ├── types/           # TypeScript interfaces mirroring backend models
    │   └── views/           # Page components per route
    ├── vite.config.ts
    └── package.json
```

### Data Flow

```
Browser (Vue SPA)
  │  Pinia store calls api/*.ts
  ▼
api/client.ts (fetch wrapper, JWT in Authorization header)
  │  HTTP to :8080/api/*
  ▼
Gin Router → AuthMiddleware (JWT) → Handler → Service → GORM → MySQL
```

### Key Design Decisions

| Concern | Approach |
|---------|----------|
| **State** | Pinia `usePosStore` is the single source of truth — menu items, cart, transactions, cash records all live here |
| **Auth** | JWT stored in `localStorage`, attached via `ApiClient`, validated by `AuthMiddleware` |
| **API layer** | `ApiClient` class wraps `fetch` with typed generic methods (`get<T>`, `post<T>`, `put<T>`, `delete<T>`); each API domain is a separate module |
| **Migrations** | GORM `AutoMigrate` on startup — no manual SQL |
| **Seeding** | Idempotent seeder checks counts before inserting |
| **Images** | Uploaded to `backend/uploads/`, served statically; placehold.co URLs in seed data |
| **Transactions** | Snapshot-based: `TransactionItem` stores `Name` + `Price` at time of sale |

---

## Serena Analysis — Symbol Map

### Backend (Go)

| Layer | Key Symbols | File |
|-------|------------|------|
| **Entry** | `main()` → `database.Connect`, `database.Migrate`, `seeder.SeedAll`, `routes.Setup` | `cmd/server/main.go` |
| **Config** | `config.Load()` → `Config{DBHost, JWTSecret, ...}` | `config/config.go` |
| **Models** | `User`, `MenuItem`, `Category`, `Transaction`, `TransactionItem`, `Table`, `CashRecord`, `Setting` | `internal/models/*.go` |
| **Handlers** | `AuthHandler`, `MenuHandler`, `TransactionHandler`, `TableHandler`, `CashHandler`, `ReportHandler`, `CategoryHandler`, `SettingHandler` | `internal/handlers/*.go` |
| **Services** | `AuthService`, `MenuService`, `TransactionService`, `TableService`, `CashService`, `ReportService`, `CategoryService`, `SettingService` | `internal/services/*.go` |
| **Middleware** | `AuthMiddleware(cfg)` — JWT validation, `CORSMiddleware()` | `internal/middleware/middleware.go` |
| **Routes** | `routes.Setup(router, cfg)` — registers all `/api/*` groups | `internal/routes/routes.go` |
| **Utils** | `HashPassword`, `CheckPassword`, `GenerateJWT`, `ParseJWT`, `GenerateTransactionID`, `Success`, `Error`, `SaveUploadedFile` | `internal/utils/*.go` |

#### API Route Map

```
Public:
  POST /api/auth/register
  POST /api/auth/login

Protected (Bearer JWT):
  GET    /api/auth/me
  GET    /api/menu
  GET    /api/menu/:id
  POST   /api/menu
  PUT    /api/menu/:id
  DELETE /api/menu/:id
  GET    /api/categories
  POST   /api/categories
  DELETE /api/categories/:id
  GET    /api/transactions          ?status=waiting|complete
  GET    /api/transactions/today
  GET    /api/transactions/:id
  POST   /api/transactions
  PUT    /api/transactions/:id/status
  GET    /api/reports/dashboard
  GET    /api/reports/sales
  GET    /api/reports/best-sellers ?period=today|week|month
  GET    /api/reports/payment-breakdown ?period=today|week|month
  GET    /api/tables
  GET    /api/tables/:id
  POST   /api/tables
  PUT    /api/tables/:id
  DELETE /api/tables/:id
  GET    /api/cash/today
  POST   /api/cash/opening
  POST   /api/cash/actual
  POST   /api/cash/closing
  GET    /api/settings
  GET    /api/settings/:key
  POST   /api/settings
  DELETE /api/settings/:key
```

### Frontend (Vue 3 / TypeScript)

| Layer | Key Symbols | File |
|-------|------------|------|
| **Entry** | `createApp`, `createPinia`, `router` | `src/main.ts` |
| **Router** | Routes with `meta.requiresAuth`, `beforeEach` guard | `src/router/index.ts` |
| **Store** | `usePosStore` (menu, cart, transactions, cash, dashboard, CRUD actions), `useAuthStore` | `src/stores/pos.ts`, `src/stores/auth.ts` |
| **API** | `api` (ApiClient instance), `menuApi`, `categoryApi`, `transactionApi`, `tableApi`, `cashApi`, `reportApi`, `settingApi`, `authApi` | `src/api/*.ts` |
| **Types** | `User`, `MenuItem`, `Category`, `Transaction`, `TransactionItem`, `Table`, `CashRecord`, `Setting`, `DashboardStats`, etc. | `src/types/api.ts` |
| **Views** | `DashboardView`, `MenuView`, `CashierView`, `OrderView`, `TableView`, `ReportsView`, `AccountingView`, `SettingsView`, `CategoriesView`, `LoginView`, `RegisterView` | `src/views/*.vue` |
| **Components** | `PageNavbar` | `src/components/PageNavbar.vue` |
| **Root** | `App.vue` — sidebar + `<RouterView>` | `src/App.vue` |

#### Route ↔ View Map

| Path | View | Auth | Sidebar |
|------|------|------|---------|
| `/login` | LoginView | public | hidden |
| `/register` | RegisterView | public | hidden |
| `/dashboard` | DashboardView | required | visible |
| `/menu` | MenuView | required | visible |
| `/cashier` | CashierView | required | visible |
| `/orders` | OrderView | required | visible |
| `/reports` | ReportsView | required | visible |
| `/tables` | TableView | required | visible |
| `/accounting` | AccountingView | required | visible |
| `/categories` | CategoriesView | required | visible |
| `/settings` | SettingsView | required | visible |

---

## Database Schema (GORM Models)

```
users               (id, name, email, password, created_at, updated_at)
categories          (id, name)
menu_items          (id, name, category_id→categories, price, image, status, is_favorite)
transactions        (id, transaction_id[unique], total, payment_method, status, table_number, customer_name, timestamp, date)
transaction_items   (id, transaction_id→transactions, menu_item_id→menu_items, name, price, quantity)
tables              (id, table_id[unique], seats, status, order_id)
cash_records        (id, date[unique], opening_cash, closing_cash, actual_cash)
settings            (id, key, value)
```

### Status Enums
- `menu_items.status`: `Available` | `Out of Stock`
- `transactions.status`: `waiting` | `complete`
- `tables.status`: `Free` | `Occupied` | `Reserved`
- `transactions.payment_method`: `cash` | `qris`

---

## Key Workflows

### Cashier → Order Creation
1. `CashierView` loads menu items + categories + tables on mount
2. Cashier browses by category tabs or searches
3. Tapping a menu card calls `pos.addToCart(menuItem)`
4. Cashier selects a Free table from the table picker grid
5. "Bayar Sekarang" opens payment modal → picks Cash/QRIS → optional customer name
6. `pos.completeTransaction(paymentMethod, tableNumber, customerName?)` calls `POST /api/transactions`
7. Backend generates `Pelanggan-XX` name if empty (daily counter reset), sets `status: "waiting"`
8. Cart clears, success overlay shown

### Order Management
1. `OrderView` loads all transactions with filter tabs (All / Waiting / Complete)
2. Cashier clicks "Complete" on a waiting order → `PUT /api/transactions/:id/status { status: "complete" }`

### Table CRUD
1. `TableView` loads all tables → card grid with status colors
2. "Add Table" → modal with table_id, seats, status, optional order_id
3. Hover cards → edit/delete buttons appear
4. Delete → confirmation dialog with undo warning

---

## Development Workflow

### Startup
```bash
# Backend
cd backend
cp .env.example .env   # configure DB credentials
go run cmd/server/main.go

# Frontend
cd frontend
pnpm install
pnpm dev
```

### Build
```bash
cd backend && go build ./...
cd frontend && pnpm build
```

### Pre-commit Checklist
- [ ] Backend: `go build ./...` passes
- [ ] Frontend: `pnpm build` passes
- [ ] New APIs have corresponding frontend types + api module methods
- [ ] New GORM models are added to `database.Migrate()` call in `main.go`
- [ ] Seed data is idempotent (check count before insert)

---

## Serena Navigation Hints

When using Serena for code navigation in this project:

- **Find all handlers for a model**: Search for `func.*Handler.*` in `internal/handlers/`
- **Trace a route to its handler**: Look in `internal/routes/routes.go` → find handler method → follow to `internal/handlers/`
- **Trace a handler to its service**: Each handler has a `service` field — find the corresponding `internal/services/` file
- **Find all API consumers of an endpoint**: Search frontend `src/api/` for the matching method name
- **Find all Vue components using a store action**: Search for `pos.` in `src/views/`

### Call Chain Example (Create Order)
```
CashierView.completeTransaction()
  → pos.completeTransaction(paymentMethod, tableNumber, customerName)
    → transactionApi.create({ items, payment_method, table_number, customer_name })
      → api.post('/transactions', data)
        → [HTTP POST :8080/api/transactions]
          → TransactionHandler.Create()
            → TransactionService.Create()
              → generateCustomerName()  (daily Pelanggan-XX counter)
              → database.DB.Create(&txn)
```

---

## RTK Planning Hints

When using RTK AI for planning changes:

1. **Identify affected layers**: Which models, services, handlers, routes, API modules, types, stores, and views?
2. **Check side effects**: Does the report service aggregate this data? Does the seeder need updating?
3. **Consider the Pinia store**: `usePosStore` is the central hub — most views read from it. New data should flow through the store.
4. **API contract**: Backend response shape must match frontend `types/api.ts` interfaces exactly.
5. **Auth**: All `/api/*` routes except `/auth/*` require JWT. New routes go in the `protected` group.
