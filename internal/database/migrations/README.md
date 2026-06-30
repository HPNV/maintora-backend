# Database Migrations

This directory contains SQL migration files that are applied automatically on application startup via Goose or similar migration runner (see `internal/database/migrate.go`).

## Migration Consolidation

The initial schema migrations (`000_init_schema.up/down.sql`, `001_add_missing_columns.up/down.sql`, and `002_complete_schema_migration.up/down.sql`) have been consolidated into a single migration pair:

- `001_init_schema_complete.up.sql`
- `001_init_schema_complete.down.sql`

This consolidation replaces the three original migration files with a single, comprehensive schema definition. The old files are retained for reference but are no longer applied by the migration runner (the migration runner tracks applied versions via the `schema_migrations` table; the consolidated migration is version `1`).

### Migration Structure

Each migration consists of two SQL files:

- `<version>_description.up.sql` – contains the SQL statements to apply the migration.
- `<version>_description.down.sql` – contains the SQL statements to roll back the migration.

The migration runner applies migrations in ascending order of the numeric prefix.

### Running Migrations

Migrations are executed automatically when the application starts (`main.go` calls `database.Migrate` in `config/db.go`). To run migrations manually, you can use the Go migration helper functions in `internal/database/migrate.go`:

```go
// Migrate applies all pending up migrations.
if err := database.Migrate(db); err != nil {
    log.Fatal(err)
}

// Rollback the last applied migration.
if err := database.MigrateDown(db); err != nil {
    log.Fatal(err)
}
```

Alternatively, if you prefer to use the Goose CLI directly, ensure the database connection parameters are set via environment variables (see `.env` or config) and run:

```sh
go run internal/database/migrate.go up
go run internal/database/migrate.go down
```

### Adding New Migrations

1. Create a new SQL pair with an incremented version number (e.g., `002_add_feature_x.up.sql` and `002_add_feature_x.down.sql`).
2. Place the files in this directory.
3. The migration runner will automatically pick them up on the next application start.

Never modify existing migration files that have already been applied in production. Instead, create new migrations.