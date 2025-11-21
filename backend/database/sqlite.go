package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type DB struct {
	conn *sql.DB
}

// NewDB creates a new database connection
func NewDB(dbPath string) (*DB, error) {
	// Ensure directory exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	conn, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	db := &DB{conn: conn}

	// Set connection pool settings
	db.conn.SetMaxOpenConns(10)
	db.conn.SetMaxIdleConns(5)
	db.conn.SetConnMaxLifetime(time.Hour)

	return db, nil
}

// Close closes the database connection
func (db *DB) Close() error {
	return db.conn.Close()
}

// Migrate runs database migrations
func (db *DB) Migrate() error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email VARCHAR(255) UNIQUE NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			name VARCHAR(255) NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS user_preferences (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			units VARCHAR(10) DEFAULT 'metric',
			temperature_min REAL DEFAULT 15.0,
			temperature_max REAL DEFAULT 30.0,
			wind_tolerance VARCHAR(10) DEFAULT 'medium',
			cloud_threshold INTEGER DEFAULT 30,
			notifications_enabled BOOLEAN DEFAULT 1,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS weather_cache (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			location_key VARCHAR(255) NOT NULL,
			data_type VARCHAR(50) NOT NULL,
			weather_data TEXT NOT NULL,
			expires_at DATETIME NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(location_key, data_type)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_users_email ON users(email)`,
		`CREATE INDEX IF NOT EXISTS idx_user_preferences_user_id ON user_preferences(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_weather_cache_location ON weather_cache(location_key)`,
		`CREATE INDEX IF NOT EXISTS idx_weather_cache_expires ON weather_cache(expires_at)`,
		`CREATE TRIGGER IF NOT EXISTS update_users_updated_at 
			AFTER UPDATE ON users
			BEGIN
				UPDATE users SET updated_at = CURRENT_TIMESTAMP WHERE id = NEW.id;
			END`,
		`CREATE TRIGGER IF NOT EXISTS update_user_preferences_updated_at 
			AFTER UPDATE ON user_preferences
			BEGIN
				UPDATE user_preferences SET updated_at = CURRENT_TIMESTAMP WHERE id = NEW.id;
			END`,
	}

	for i, migration := range migrations {
		log.Printf("Running migration %d/%d", i+1, len(migrations))
		if _, err := db.conn.Exec(migration); err != nil {
			return fmt.Errorf("migration %d failed: %w", i+1, err)
		}
	}

	log.Println("All migrations completed successfully")
	return nil
}

// GetConn returns the underlying database connection
func (db *DB) GetConn() *sql.DB {
	return db.conn
}

// CleanupExpiredCache removes expired cache entries
func (db *DB) CleanupExpiredCache() error {
	query := `DELETE FROM weather_cache WHERE expires_at < CURRENT_TIMESTAMP`
	result, err := db.conn.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to cleanup expired cache: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected > 0 {
		log.Printf("Cleaned up %d expired cache entries", rowsAffected)
	}

	return nil
}