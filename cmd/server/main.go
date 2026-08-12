package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"job-application-api/config"
	"job-application-api/internal/database"
	"job-application-api/routes"

	"github.com/gin-gonic/gin"
)

// main is the application entry point.
//
// Go concept: Every Go program starts at func main() in package main.
// Unlike PHP (where the framework bootstraps itself) or Node.js (where
// require() cascades), in Go you explicitly wire everything together here
// (or in functions called from here). This explicitness is intentional —
// it makes the startup sequence easy to read and debug.
//
// The rule: keep main() thin. It should only:
//   1. Load configuration
//   2. Set up the router
//   3. Start the server
//   4. Handle graceful shutdown
//
// All real logic lives in config/, routes/, handlers/, services/, repositories/.
func main() {
	// ── 1. Configure structured logging ───────────────────────────────────────
	// log/slog is Go 1.21+'s built-in structured logger.
	// We configure it to write JSON to stdout so log aggregators (e.g. Loki,
	// Datadog, CloudWatch) can parse it automatically.
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	// ── 2. Load configuration ─────────────────────────────────────────────────
	// config.Load() reads .env and/or system environment variables.
	// We call log.Fatal if config fails — the app cannot run without config,
	// so crashing early with a clear message is correct behavior.
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	// ── 3. Set Gin mode ───────────────────────────────────────────────────────
	// In production, Gin should run in "release" mode which:
	//   - Disables debug output
	//   - Disables route listing at startup
	//   - Enables performance optimizations
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// ── 4. Connect to the database ────────────────────────────────────────────
	// database.Connect() opens the MySQL connection, configures the pool,
	// and runs AutoMigrate. We pass cfg so it can read DB_HOST, DB_USER, etc.
	// If the DB is unreachable at startup, we fail fast — the app is useless
	// without a database connection.
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	// ── 5. Create the router and register routes ──────────────────────────────
	router := gin.New() // gin.New() creates a blank router with no default middleware.
	// We use gin.New() instead of gin.Default() so we control exactly which
	// middleware is attached (our custom logger and CORS, not Gin's defaults).
	// db is passed so routes.go can wire repositories → services → handlers.
	routes.Setup(router, cfg, db)

	// ── 6. Create the HTTP server ─────────────────────────────────────────────
	// We configure http.Server explicitly rather than calling router.Run()
	// because http.Server lets us set timeouts and enables graceful shutdown.
	//
	// Common beginner mistake: calling router.Run() is fine for demos, but it
	// gives you no control over timeouts or graceful shutdown. Always use
	// http.Server in production code.
	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.AppPort),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// ── 7. Start server in a goroutine ────────────────────────────────────────
	// Go concept: A goroutine is a lightweight concurrent function, started with
	// the `go` keyword. It's similar to running an async function in JavaScript,
	// but cheaper (Go can run millions of goroutines simultaneously).
	//
	// We start the server in a goroutine because server.ListenAndServe() blocks
	// indefinitely. If we called it directly, the graceful shutdown code below
	// would never be reached.
	go func() {
		slog.Info("server starting", slog.String("port", cfg.AppPort), slog.String("env", cfg.AppEnv))

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server failed to start: %v", err)
		}
	}()

	// ── 8. Graceful shutdown ──────────────────────────────────────────────────
	// Go concept: Channels are typed conduits for communication between goroutines.
	// Here, signal.Notify sends OS signals (Ctrl+C = SIGINT, kill = SIGTERM)
	// into the quit channel. The main goroutine blocks on <-quit until one arrives.
	//
	// Why graceful shutdown?
	// Without it, killing the process mid-request drops responses and corrupts
	// DB transactions. With graceful shutdown, the server:
	//   1. Stops accepting new requests
	//   2. Waits for in-flight requests to complete (up to the timeout)
	//   3. Then exits cleanly
	//
	// In Node.js/Express you'd achieve this with process.on('SIGTERM', ...).
	// In Laravel/PHP this is handled at the process manager level (Supervisor).
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit // Block here until a shutdown signal is received

	slog.Info("shutting down server gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}

	slog.Info("server exited cleanly")
}
