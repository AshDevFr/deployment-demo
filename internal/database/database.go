package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq" // PostgreSQL driver
)

// DB holds the database connection
type DB struct {
	*sql.DB
}

// NewFromEnv creates a new database connection using DATABASE_URI environment variable
func NewFromEnv() (*DB, error) {
	databaseURI := os.Getenv("DATABASE_URI")
	if databaseURI == "" {
		return nil, fmt.Errorf("DATABASE_URI environment variable is required")
	}

	log.Printf("DB: Using DATABASE_URI for connection")
	return newConnection(databaseURI)
}

// newConnection creates a new database connection with the given connection string
func newConnection(connStr string) (*DB, error) {
	log.Printf("DB: Attempting to connect to database")

	// Open database connection
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Printf("DB: Failed to open database connection: %v", err)
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Test the connection
	if err := db.Ping(); err != nil {
		log.Printf("DB: Failed to ping database: %v", err)
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Printf("DB: Successfully connected to database")
	return &DB{db}, nil
}

// HealthCheck performs a database health check by executing SELECT 1
func (db *DB) HealthCheck() error {
	log.Printf("DB: Performing health check (SELECT 1)")

	var result int
	err := db.QueryRow("SELECT 1").Scan(&result)
	if err != nil {
		log.Printf("DB: Health check failed: %v", err)
		return fmt.Errorf("health check failed: %w", err)
	}
	if result != 1 {
		log.Printf("DB: Health check returned unexpected result: %d", result)
		return fmt.Errorf("health check returned unexpected result: %d", result)
	}

	log.Printf("DB: Health check passed (result: %d)", result)
	return nil
}

// GetInfo returns database information for version endpoints
func (db *DB) GetInfo() (map[string]interface{}, error) {
	log.Printf("DB: Retrieving database information")

	info := make(map[string]interface{})

	// Get PostgreSQL version
	var version string
	err := db.QueryRow("SELECT version()").Scan(&version)
	if err != nil {
		log.Printf("DB: Failed to get version: %v", err)
		return nil, fmt.Errorf("failed to get database version: %w", err)
	}
	info["version"] = version

	// Get current database name
	var dbName string
	err = db.QueryRow("SELECT current_database()").Scan(&dbName)
	if err != nil {
		log.Printf("DB: Failed to get database name: %v", err)
		return nil, fmt.Errorf("failed to get database name: %w", err)
	}
	info["database_name"] = dbName

	// Get current user
	var user string
	err = db.QueryRow("SELECT current_user").Scan(&user)
	if err != nil {
		log.Printf("DB: Failed to get user: %v", err)
		return nil, fmt.Errorf("failed to get database user: %w", err)
	}
	info["user"] = user

	// Get current timestamp
	var now time.Time
	err = db.QueryRow("SELECT now()").Scan(&now)
	if err != nil {
		log.Printf("DB: Failed to get timestamp: %v", err)
		return nil, fmt.Errorf("failed to get database timestamp: %w", err)
	}
	info["timestamp"] = now.Format(time.RFC3339)

	// Get connection count (approximate)
	var connections int
	err = db.QueryRow("SELECT count(*) FROM pg_stat_activity WHERE state = 'active'").Scan(&connections)
	if err != nil {
		log.Printf("DB: Failed to get connection count: %v", err)
		// Don't fail for this one, just log and continue
		info["active_connections"] = "unknown"
	} else {
		info["active_connections"] = connections
	}

	log.Printf("DB: Retrieved database information successfully")
	return info, nil
}

// Close closes the database connection
func (db *DB) Close() error {
	log.Printf("DB: Closing database connection")
	return db.DB.Close()
}
