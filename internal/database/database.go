package database

import (
	"fmt"
	"log/slog"
	"time"

	"job-application-api/config"
	"job-application-api/internal/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB is the package-level database instance.
// In Go, package-level variables are accessible throughout the package.
// We expose it so other packages (repositories) can use it.
//
// Go concept: Unlike PHP where you'd use a service container (Laravel's
// app()->make('db')), in Go we pass *gorm.DB explicitly via dependency
// injection into repository constructors. This package provides the
// initializer — main.go calls Connect() and passes the result around.
var DB *gorm.DB

// Connect initializes a MySQL connection using GORM and returns the *gorm.DB
// instance. It also configures connection pooling and runs auto-migration.
//
// Go concept: Returning (*gorm.DB, error) follows Go's convention of
// returning the result and an error together. The caller decides what to do
// if the error is non-nil (usually log.Fatal at startup).
func Connect(cfg *config.AppConfig) (*gorm.DB, error) {
	// Build the DSN (Data Source Name) — MySQL connection string.
	// Format: user:password@tcp(host:port)/dbname?params
	//
	// Key params explained:
	//   charset=utf8mb4       → full Unicode support (including emojis)
	//   parseTime=True        → auto-parse MySQL DATETIME into Go time.Time
	//   loc=Local             → use server's local timezone
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)

	// Configure GORM's built-in logger based on environment.
	// In development: log all SQL queries (helpful for debugging N+1 problems).
	// In production: only log slow queries and errors.
	gormLogLevel := logger.Silent
	if cfg.AppEnv == "development" {
		gormLogLevel = logger.Info
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(gormLogLevel),

		// DisableForeignKeyConstraintWhenMigrating: false (default) means GORM
		// will create foreign key constraints during AutoMigrate. Keep this
		// enabled for data integrity.
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// ── Connection Pool Configuration ─────────────────────────────────────────
	// Get the underlying *sql.DB to configure the connection pool.
	//
	// Go concept: GORM wraps the standard library's database/sql package.
	// The connection pool is managed by database/sql, not GORM.
	//
	// Why connection pooling matters:
	// Opening a new DB connection for every request is expensive (TCP handshake,
	// MySQL auth, etc.). A pool keeps connections open and reuses them.
	//
	// Laravel equivalent: config/database.php → 'pool' settings.
	// Express equivalent: mysql2 pool configuration.
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	// Maximum number of open connections to the database.
	// Too high = MySQL gets overwhelmed. Too low = requests queue up.
	// 25 is a sensible default for a small-to-medium API.
	sqlDB.SetMaxOpenConns(25)

	// Maximum number of idle connections kept in the pool.
	// Idle connections are kept open to avoid reconnection overhead.
	sqlDB.SetMaxIdleConns(10)

	// Maximum lifetime of a connection. After this time, the connection is
	// closed and replaced. Prevents stale connections (e.g., after MySQL
	// server restarts or firewall timeouts).
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	// Maximum time a connection can sit idle before being closed.
	sqlDB.SetConnMaxIdleTime(10 * time.Minute)

	slog.Info("database connected", slog.String("host", cfg.DBHost), slog.String("name", cfg.DBName))

	// ── Auto Migration ────────────────────────────────────────────────────────
	// AutoMigrate creates or updates tables to match the model structs.
	// It NEVER drops columns or tables — it is additive only (safe to run
	// on existing databases).
	//
	// Order matters: migrate models with no foreign key dependencies first.
	// - users and companies have no FKs
	// - jobs depends on companies
	// - applications depends on users and jobs
	// - interviews depends on applications
	if err := runMigrations(db); err != nil {
		return nil, fmt.Errorf("database migration failed: %w", err)
	}

	DB = db
	return db, nil
}

// runMigrations runs GORM's AutoMigrate for all models in dependency order.
func runMigrations(db *gorm.DB) error {
	slog.Info("running database migrations...")

	err := db.AutoMigrate(
		&model.User{},        // no foreign keys
		&model.Company{},     // no foreign keys
		&model.Job{},         // depends on Company
		&model.Application{}, // depends on User, Job
		&model.Interview{},   // depends on Application
	)
	if err != nil {
		return err
	}

	slog.Info("database migrations completed")
	return nil
}

// Ping checks if the database connection is alive.
// Useful for health checks and readiness probes.
func Ping(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Ping()
}
