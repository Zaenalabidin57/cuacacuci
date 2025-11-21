package database

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func Initialize(databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", databaseURL)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	log.Println("Database connection established")
	return db, nil
}

func RunMigrations(db *sql.DB) error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email TEXT UNIQUE NOT NULL,
			password_hash TEXT NOT NULL,
			name TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS user_preferences (
			user_id INTEGER PRIMARY KEY,
			units TEXT DEFAULT 'metric',
			min_temperature REAL DEFAULT 15.0,
			max_temperature REAL DEFAULT 30.0,
			wind_tolerance TEXT DEFAULT 'medium',
			cloud_threshold INTEGER DEFAULT 30,
			optimal_days BOOLEAN DEFAULT 1,
			weather_changes BOOLEAN DEFAULT 1,
			morning_forecast BOOLEAN DEFAULT 1,
			FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS saved_locations (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			latitude REAL NOT NULL,
			longitude REAL NOT NULL,
			is_default BOOLEAN DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS weather_cache (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			latitude REAL NOT NULL,
			longitude REAL NOT NULL,
			data_type TEXT NOT NULL,
			response_data TEXT NOT NULL,
			expires_at DATETIME NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(latitude, longitude, data_type)
		)`,
		`CREATE TABLE IF NOT EXISTS drying_scores (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			latitude REAL NOT NULL,
			longitude REAL NOT NULL,
			date DATE NOT NULL,
			score INTEGER NOT NULL,
			classification TEXT NOT NULL,
			sunshine_factor REAL,
			cloud_coverage_factor REAL,
			precipitation_factor REAL,
			wind_speed_factor REAL,
			humidity_factor REAL,
			best_times TEXT,
			recommendation TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(latitude, longitude, date)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_weather_cache_location ON weather_cache(latitude, longitude)`,
		`CREATE INDEX IF NOT EXISTS idx_weather_cache_expires ON weather_cache(expires_at)`,
		`CREATE INDEX IF NOT EXISTS idx_drying_scores_location_date ON drying_scores(latitude, longitude, date)`,
		`CREATE INDEX IF NOT EXISTS idx_saved_locations_user ON saved_locations(user_id)`,
	}

	for _, migration := range migrations {
		if _, err := db.Exec(migration); err != nil {
			return err
		}
	}

	log.Println("Database migrations completed")
	return nil
}