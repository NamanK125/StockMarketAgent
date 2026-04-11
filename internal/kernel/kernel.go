package kernel

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"stockbroker-agent/internal/api"
	"stockbroker-agent/internal/eventbus"
	"stockbroker-agent/internal/log"
)

// Kernel is the central orchestrator that manages all subsystems.
type Kernel struct {
	config     *KernelConfig
	logger     *slog.Logger
	db         *sql.DB
	eventBus   eventbus.EventBus
	grpcServer *api.GRPCServer
	ctx        context.Context
	cancel     context.CancelFunc
	startTime  time.Time
	version    string
}

// NewKernel creates a new Kernel instance.
func NewKernel(cfg *KernelConfig, version string) (*Kernel, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config is required")
	}

	ctx, cancel := context.WithCancel(context.Background())

	k := &Kernel{
		config:    cfg,
		logger:    slog.Default(),
		ctx:       ctx,
		cancel:    cancel,
		startTime: time.Now(),
		version:   version,
	}

	return k, nil
}

// Start boots the kernel and all subsystems.
// This blocks until context is canceled or an error occurs.
func (k *Kernel) Start(ctx context.Context) error {
	log.Info(ctx, "Starting kernel...")

	// Step 1: Open SQLite database
	log.Info(ctx, "Opening SQLite database", "path", k.config.Kernel.DBPath)
	db, err := sql.Open("sqlite3", k.config.Kernel.DBPath)
	if err != nil {
		return fmt.Errorf("failed to open SQLite: %w", err)
	}
	k.db = db

	// Enable WAL mode for better concurrency
	if _, err := db.ExecContext(ctx, "PRAGMA journal_mode=WAL"); err != nil {
		k.db.Close()
		return fmt.Errorf("failed to enable WAL mode: %w", err)
	}

	// Step 2: Run migrations
	log.Info(ctx, "Running database migrations")
	if err := k.runMigrations(ctx); err != nil {
		k.db.Close()
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	// Step 3: Create EventBus
	log.Info(ctx, "Creating EventBus")
	k.eventBus = eventbus.NewEventBus()

	// Step 4: Ledger placeholder (Phase 2)
	log.Info(ctx, "OrderLedger interface ready (Phase 2 implementation)")

	// Step 5: Create gRPC server
	grpcAddr := k.config.GRPCAddr()
	log.Info(ctx, "Creating gRPC server", "addr", grpcAddr)
	grpcServer, err := api.NewGRPCServer(grpcAddr, k, k.version)
	if err != nil {
		k.db.Close()
		return fmt.Errorf("failed to create gRPC server: %w", err)
	}
	k.grpcServer = grpcServer

	// Step 6: Start EventBus
	log.Info(ctx, "Starting EventBus")
	if err := k.eventBus.Start(ctx); err != nil {
		k.db.Close()
		return fmt.Errorf("failed to start EventBus: %w", err)
	}

	// Step 7: Start gRPC server (in goroutine)
	log.Info(ctx, "Starting gRPC server")
	go func() {
		if err := k.grpcServer.Start(k.ctx); err != nil {
			log.Error(k.ctx, "gRPC server error", "error", err)
		}
	}()

	// Give gRPC server a moment to start
	time.Sleep(100 * time.Millisecond)
	log.Info(ctx, "Kernel started successfully", "addr", k.grpcServer.Addr())

	// Block until context is canceled
	<-k.ctx.Done()
	return nil
}

// Shutdown gracefully shuts down the kernel and all subsystems.
func (k *Kernel) Shutdown(timeout time.Duration) error {
	log.Info(context.Background(), "Shutting down kernel...")

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// Stop gRPC server
	if k.grpcServer != nil {
		log.Info(ctx, "Stopping gRPC server")
		if err := k.grpcServer.Stop(timeout); err != nil {
			log.Error(ctx, "gRPC server stop error", "error", err)
		}
	}

	// Stop EventBus
	if k.eventBus != nil {
		log.Info(ctx, "Stopping EventBus")
		if err := k.eventBus.Stop(timeout); err != nil {
			log.Error(ctx, "EventBus stop error", "error", err)
		}
	}

	// Close database
	if k.db != nil {
		log.Info(ctx, "Closing SQLite database")
		if err := k.db.Close(); err != nil {
			log.Error(ctx, "database close error", "error", err)
		}
	}

	log.Info(ctx, "Shutdown complete")
	return nil
}

// EventBus returns the EventBus instance.
func (k *Kernel) EventBus() eventbus.EventBus {
	return k.eventBus
}

// Logger returns the default logger.
func (k *Kernel) Logger() *slog.Logger {
	return slog.Default()
}

// DB returns the database connection.
func (k *Kernel) DB() *sql.DB {
	return k.db
}

// Context returns the kernel context.
func (k *Kernel) Context() context.Context {
	return k.ctx
}

// Cancel cancels the kernel context.
func (k *Kernel) Cancel() {
	k.cancel()
}

// Uptime returns how long the kernel has been running.
func (k *Kernel) Uptime() time.Duration {
	return time.Since(k.startTime)
}

// StartTime returns when the kernel started.
func (k *Kernel) StartTime() time.Time {
	return k.startTime
}

// runMigrations applies database schema migrations.
func (k *Kernel) runMigrations(ctx context.Context) error {
	// Read and execute migrations.sql
	migrations := `
	CREATE TABLE IF NOT EXISTS order_intents (
		intent_id           TEXT PRIMARY KEY,
		agent_id            TEXT NOT NULL,
		thesis_id           TEXT NOT NULL,
		symbol              TEXT NOT NULL,
		direction           TEXT NOT NULL,
		status              TEXT NOT NULL DEFAULT 'CREATED',
		planned_qty         REAL NOT NULL,
		filled_qty          REAL NOT NULL DEFAULT 0,
		avg_entry_price     REAL NOT NULL DEFAULT 0,
		stop_loss_price     REAL NOT NULL,
		trailing_stop_pct   REAL NOT NULL DEFAULT 0,
		trailing_stop_level REAL NOT NULL DEFAULT 0,
		highest_since_entry REAL NOT NULL DEFAULT 0,
		broker_order_id     TEXT,
		exit_reason         TEXT,
		avg_exit_price      REAL NOT NULL DEFAULT 0,
		realized_pnl_usd    REAL NOT NULL DEFAULT 0,
		risk_ratio_actual   REAL NOT NULL DEFAULT 0,
		scan_skill_ids      TEXT,
		entry_skill_ids     TEXT,
		exit_skill_ids      TEXT,
		created_at          DATETIME NOT NULL,
		submitted_at        DATETIME,
		filled_at           DATETIME,
		closed_at           DATETIME,
		updated_at          DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS audit_log (
		entry_id        TEXT PRIMARY KEY,
		timestamp       DATETIME NOT NULL,
		agent_id        TEXT NOT NULL,
		action          TEXT NOT NULL,
		intent_id       TEXT,
		decision        TEXT NOT NULL,
		reason          TEXT,
		risk_level      TEXT
	);

	CREATE INDEX IF NOT EXISTS idx_order_intents_agent_id ON order_intents(agent_id);
	CREATE INDEX IF NOT EXISTS idx_order_intents_status ON order_intents(status);
	CREATE INDEX IF NOT EXISTS idx_order_intents_symbol ON order_intents(symbol);
	CREATE INDEX IF NOT EXISTS idx_audit_log_timestamp ON audit_log(timestamp);
	CREATE INDEX IF NOT EXISTS idx_audit_log_agent_id ON audit_log(agent_id);
	`

	if _, err := k.db.ExecContext(ctx, migrations); err != nil {
		return fmt.Errorf("migration failed: %w", err)
	}

	return nil
}

// Implement api.KernelInterface for gRPC stats

// GetEventBusStats returns EventBus statistics.
func (k *Kernel) GetEventBusStats() api.EventBusStats {
	if k.eventBus == nil {
		return api.EventBusStats{}
	}
	stats := k.eventBus.Stats()
	return api.EventBusStats{
		PublishedCount:  stats.PublishedCount,
		DroppedCount:    stats.DroppedCount,
		SubscriberCount: stats.SubscriberCount,
		EventsInFlight:  stats.EventsInFlight,
	}
}

// GetPortfolioStats returns portfolio statistics (stub for Phase 2).
func (k *Kernel) GetPortfolioStats() api.PortfolioStats {
	// TODO: Implement in Phase 2 when portfolio tracking exists
	return api.PortfolioStats{}
}

// GetRiskStats returns risk statistics (stub for Phase 2).
func (k *Kernel) GetRiskStats() api.RiskStats {
	// TODO: Implement in Phase 2 when risk tracking exists
	return api.RiskStats{}
}

// GetAgentsCount returns the number of running agents (stub for Phase 2).
func (k *Kernel) GetAgentsCount() int {
	// TODO: Implement in Phase 2 when agents exist
	return 0
}

// GetOpenPositionsCount returns the number of open positions (stub for Phase 2).
func (k *Kernel) GetOpenPositionsCount() int {
	// TODO: Implement in Phase 2 when positions tracking exists
	return 0
}

// GetBrokerType returns the broker type.
func (k *Kernel) GetBrokerType() string {
	return k.config.Kernel.Broker
}
