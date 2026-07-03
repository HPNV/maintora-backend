package database

import (
	"embed"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// SchemaMigration tracks which migrations have been applied
type SchemaMigration struct {
	ID        uint   `gorm:"primaryKey"`
	Version   string `gorm:"uniqueIndex;size=255;not null"`
	AppliedAt time.Time
	Checksum  string `gorm:"size=64"`
}

func getAllMigrations() ([]string, error) {
	entries, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		return nil, fmt.Errorf("failed to read migrations directory: %w", err)
	}

	var migrations []string
	for _, entry := range entries {
		if !entry.IsDir() {
			migrations = append(migrations, entry.Name())
		}
	}
	sort.Strings(migrations)
	return migrations, nil
}

func getMigrationVersions() ([]string, error) {
	entries, err := getAllMigrations()
	if err != nil {
		return nil, err
	}

	// Extract version (prefix) from migration files
	versions := make(map[string]bool)
	for _, name := range entries {
		// Format: {version}.{direction}.sql (e.g., 000_init_schema.up.sql)
		var version string
		fmt.Sscanf(name, "%s", &version) // Extract first word (the version number)
		// Actually extract the numeric prefix properly
		for i := 0; i < len(name); i++ {
			if name[i] == '_' {
				versions[name[:i]] = true
				break
			}
		}
	}

	var sorted []string
	for v := range versions {
		sorted = append(sorted, v)
	}
	sort.Strings(sorted)
	return sorted, nil
}

func runMigrationFile(db *gorm.DB, version, direction string) error {
	// Find the actual migration file that matches the version and direction
	entries, err := getAllMigrations()
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %w", err)
	}

	var filename string
	for _, name := range entries {
		// Check if this file matches our version and direction
		// Expected format: {version}_{description}.{direction}.sql
		if strings.HasPrefix(name, version+"_") && strings.HasSuffix(name, "."+direction+".sql") {
			filename = name
			break
		}
	}

	if filename == "" {
		return fmt.Errorf("migration file not found for version %s and direction %s", version, direction)
	}

	content, err := migrationsFS.ReadFile("migrations/" + filename)
	if err != nil {
		return fmt.Errorf("failed to read migration %s: %w", filename, err)
	}

	// Split into individual statements
	statements := splitStatements(string(content))
	for _, stmt := range statements {
		stmt = trimSQL(stmt)
		if stmt == "" {
			continue
		}
		if err := db.Exec(stmt).Error; err != nil {
			return fmt.Errorf("failed to execute statement in %s: %w", filename, err)
		}
	}

	if direction == "up" {
		// Record the migration
		migration := SchemaMigration{
			Version:   version,
			AppliedAt: time.Now(),
		}
		if err := db.Exec(
			"INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)",
			migration.Version, migration.AppliedAt,
		).Error; err != nil {
			return fmt.Errorf("failed to record migration %s: %w", version, err)
		}
		log.Printf("✅ Applied migration: %s", version)
	} else if direction == "down" {
		if err := db.Exec(
			"DELETE FROM schema_migrations WHERE version = ?", version,
		).Error; err != nil {
			return fmt.Errorf("failed to remove migration record for %s: %w", version, err)
		}
		log.Printf("⬇️  Rolled back migration: %s", version)
	}

	return nil
}

func splitStatements(sql string) []string {
	var statements []string
	var current string
	inString := false
	stringChar := byte(0)

	for i := 0; i < len(sql); i++ {
		c := sql[i]
		if !inString && (c == '\'' || c == '"') {
			inString = true
			stringChar = c
		} else if inString && c == stringChar {
			if i+1 < len(sql) && sql[i+1] == stringChar {
				current += string(c)
				current += string(c)
				i++
				continue
			}
			inString = false
		} else if !inString && c == ';' {
			statements = append(statements, current)
			current = ""
			continue
		}
		current += string(c)
	}

	if trimmed := trimSQL(current); trimmed != "" {
		statements = append(statements, trimmed)
	}

	return statements
}

func trimSQL(s string) string {
	// Remove leading/trailing whitespace and semicolons
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\n' || s[0] == '\r' || s[0] == '\t') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\n' || s[len(s)-1] == '\r' || s[len(s)-1] == '\t' || s[len(s)-1] == ';') {
		s = s[:len(s)-1]
	}
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\n' || s[0] == '\r' || s[0] == '\t') {
		s = s[1:]
	}
	return s
}

// Migrate runs all pending migrations
func Migrate(db *gorm.DB) error {
	// Ensure the schema_migrations table exists
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			id SERIAL PRIMARY KEY,
			version VARCHAR(255) UNIQUE NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`).Error; err != nil {
		return fmt.Errorf("failed to create schema_migrations table: %w", err)
	}

	// Get applied migrations
	var applied []SchemaMigration
	if err := db.Order("version ASC").Find(&applied).Error; err != nil {
		return fmt.Errorf("failed to read applied migrations: %w", err)
	}
	appliedMap := make(map[string]bool)
	for _, m := range applied {
		appliedMap[m.Version] = true
	}

	// Get all available migrations
	versions, err := getMigrationVersions()
	if err != nil {
		return fmt.Errorf("failed to get migration versions: %w", err)
	}

	// Run pending migrations
	count := 0
	for _, version := range versions {
		if !appliedMap[version] {
			if err := runMigrationFile(db, version, "up"); err != nil {
				return fmt.Errorf("migration %s failed: %w", version, err)
			}
			count++
		}
	}

	if count == 0 {
		log.Println("✅ Database is up to date, no pending migrations")
	} else {
		log.Printf("✅ Applied %d migration(s)", count)
	}

	return nil
}

// MigrateDown rolls back the last migration
func MigrateDown(db *gorm.DB) error {
	var last SchemaMigration
	if err := db.Order("version DESC").First(&last).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			log.Println("No migrations to roll back")
			return nil
		}
		return fmt.Errorf("failed to find last migration: %w", err)
	}

	return runMigrationFile(db, last.Version, "down")
}

// MigrateDownTo rolls back migrations to a specific version
func MigrateDownTo(db *gorm.DB, targetVersion string) error {
	var applied []SchemaMigration
	if err := db.Order("version DESC").Find(&applied).Error; err != nil {
		return fmt.Errorf("failed to read applied migrations: %w", err)
	}

	for _, m := range applied {
		if m.Version <= targetVersion {
			break
		}
		if err := runMigrationFile(db, m.Version, "down"); err != nil {
			return fmt.Errorf("rollback of %s failed: %w", m.Version, err)
		}
	}
	return nil
}

// ConnectAndMigrate connects to DB and runs migrations, returns the connection
func ConnectAndMigrate() (*gorm.DB, error) {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found: %v", err)
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		host := os.Getenv("DB_HOST")
		if host == "" {
			host = "localhost"
		}
		port := os.Getenv("DB_PORT")
		if port == "" {
			port = "5432"
		}
		user := os.Getenv("DB_USER")
		if user == "" {
			user = "postgres"
		}
		password := os.Getenv("DB_PASSWORD")
		if password == "" {
			password = "postgres"
		}
		dbname := os.Getenv("DB_NAME")
		if dbname == "" {
			dbname = "maintora"
		}

		dsn = fmt.Sprintf("postgres://%s:%s@%s:%s/%s", user, password, host, port, dbname)
		fmt.Println("Using DSN:", dsn) // Debugging line to print the DSN
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := Migrate(db); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	return db, nil
}
