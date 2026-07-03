# Codebase: Maintora/Backend

## Overview
Backend API for Maintora — a maintenance management platform. Built with Go 1.26, Gin web framework, GORM with PostgreSQL.

## Architecture
**Layered architecture:**
- `main.go` — entry point, wires up containers, registers routes, starts server on `:8080`
- `handler/` — HTTP handlers (Gin), thin layer that parses requests and calls services
- `service/` — business logic layer, holds transactional logic
- `repository/` — data access layer (GORM), direct DB operations
- `model/` — GORM model structs
- `config/db.go` — DB connection bootstrap → delegates to `database/`
- `database/` — migration system (embedded SQL files via `//go:embed`)

**DI pattern:** Repository Container → Service Container → Handlers
- `repository.NewContainer(db)` creates all repos sharing one DB connection
- `service.NewContainer(repos, jwtSecret, tokenExpiry)` creates all services
- Handlers receive `*service.Container` and pick the services they need

## Key Files

| File | Purpose |
|------|---------|
| `main.go` | Entry point, DI wiring, route registration, server start |
| `config/db.go` | Wraps `database.ConnectAndMigrate()` |
| `internal/database/migrate.go` | Embedded SQL migration runner |
| `internal/handler/user.go` | User CRUD + login handlers |
| `internal/service/container.go` | Service DI container (8 services) |
| `internal/repository/container.go` | Repository DI container (8 repos) |

## Models (all under `internal/model/`)
User, Employee, Asset, AssetCategory, AssetLocation, Company, MaintenanceSchedule, MaintenanceScheduleTemplate, WorkOrder, Comment, Notification, ActivityLog, Attachment, ChecklistResult, ChecklistTemplate, Credentials, MaintenanceHistory

## Database
- PostgreSQL via GORM
- Migration system: embedded `.up.sql` / `.down.sql` files in `internal/database/migrations/`
- `SchemaMigration` table tracks applied versions with checksums
- Auto-migrates on startup via `ConnectAndMigrate()`

## Auth
- JWT-based (golang-jwt/jwt/v5)
- Secret from `JWT_SECRET` env var (falls back to default for dev)
- Token expiry: 7 days default, configurable via `TOKEN_EXPIRY_HOURS`
- Password hashing via `golang.org/x/crypto`
- Login at `POST /users/login`

## Current Status
- Only user handler fully wired; asset, company, employee handlers exist as scaffolding
- Routes: `/users` CRUD + login, `/ping`
- Migrations recently consolidated
- **Fixed:** All models now have `column:id` tags matching SQL migration (was using `guid` column name, DB uses `id`)
- **Fixed:** User model has transient `Password` field for registration (was `json:"-"` on PasswordHash, couldn't accept passwords)
- **Seeded:** Dev Corp company + dev@example.com / dummy123 (ADMIN role)

## Known Issues (before this session)
- All other repos (asset, company, etc.) also need `guid` → `id` column fix in their repository `Where` clauses
- Only user routes are registered; other handlers exist but have no routes

## Guidelines for Me
- Follow existing patterns: handler → service → repository layering
- Use the same DI container pattern for new features
- GORM for all DB operations, embedded SQL for schema migrations
- Go 1.26 standard library conventions
