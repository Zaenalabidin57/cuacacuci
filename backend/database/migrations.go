package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"weather-drying-app/api/models"
)

// UserRepository handles user-related database operations
type UserRepository struct {
	db *DB
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *DB) *UserRepository {
	return &UserRepository{db: db}
}

// CreateUser creates a new user
func (r *UserRepository) CreateUser(user *models.User) error {
	query := `INSERT INTO users (email, password_hash, name) VALUES (?, ?, ?)`
	result, err := r.db.conn.Exec(query, user.Email, user.Password, user.Name)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get user ID: %w", err)
	}

	user.ID = int(id)
	return nil
}

// GetUserByEmail retrieves a user by email
func (r *UserRepository) GetUserByEmail(email string) (*models.User, error) {
	query := `SELECT id, email, password_hash, name, created_at, updated_at FROM users WHERE email = ?`
	user := &models.User{}
	
	err := r.db.conn.QueryRow(query, email).Scan(
		&user.ID, &user.Email, &user.Password, &user.Name,
		&user.CreatedAt, &user.UpdatedAt,
	)
	
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

// GetUserByID retrieves a user by ID
func (r *UserRepository) GetUserByID(id int) (*models.User, error) {
	query := `SELECT id, email, password_hash, name, created_at, updated_at FROM users WHERE id = ?`
	user := &models.User{}
	
	err := r.db.conn.QueryRow(query, id).Scan(
		&user.ID, &user.Email, &user.Password, &user.Name,
		&user.CreatedAt, &user.UpdatedAt,
	)
	
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

// PreferencesRepository handles user preferences database operations
type PreferencesRepository struct {
	db *DB
}

// NewPreferencesRepository creates a new preferences repository
func NewPreferencesRepository(db *DB) *PreferencesRepository {
	return &PreferencesRepository{db: db}
}

// CreatePreferences creates default preferences for a user
func (r *PreferencesRepository) CreatePreferences(userID int) (*models.UserPreferences, error) {
	query := `INSERT INTO user_preferences (user_id) VALUES (?)`
	result, err := r.db.conn.Exec(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to create preferences: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("failed to get preferences ID: %w", err)
	}

	return r.GetPreferencesByUserID(userID)
}

// GetPreferencesByUserID retrieves preferences by user ID
func (r *PreferencesRepository) GetPreferencesByUserID(userID int) (*models.UserPreferences, error) {
	query := `SELECT id, user_id, units, temperature_min, temperature_max, 
			  wind_tolerance, cloud_threshold, notifications_enabled, 
			  created_at, updated_at FROM user_preferences WHERE user_id = ?`
	
	prefs := &models.UserPreferences{}
	
	err := r.db.conn.QueryRow(query, userID).Scan(
		&prefs.ID, &prefs.UserID, &prefs.Units, &prefs.TemperatureMin, &prefs.TemperatureMax,
		&prefs.WindTolerance, &prefs.CloudThreshold, &prefs.NotificationsEnabled,
		&prefs.CreatedAt, &prefs.UpdatedAt,
	)
	
	if err == sql.ErrNoRows {
		return r.CreatePreferences(userID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get preferences: %w", err)
	}

	return prefs, nil
}

// UpdatePreferences updates user preferences
func (r *PreferencesRepository) UpdatePreferences(prefs *models.UserPreferences) error {
	query := `UPDATE user_preferences SET units = ?, temperature_min = ?, temperature_max = ?,
			  wind_tolerance = ?, cloud_threshold = ?, notifications_enabled = ?
			  WHERE user_id = ?`
	
	_, err := r.db.conn.Exec(query, 
		prefs.Units, prefs.TemperatureMin, prefs.TemperatureMax,
		prefs.WindTolerance, prefs.CloudThreshold, prefs.NotificationsEnabled,
		prefs.UserID,
	)
	
	if err != nil {
		return fmt.Errorf("failed to update preferences: %w", err)
	}

	return nil
}

// CacheRepository handles weather cache database operations
type CacheRepository struct {
	db *DB
}

// NewCacheRepository creates a new cache repository
func NewCacheRepository(db *DB) *CacheRepository {
	return &CacheRepository{db: db}
}

// SetCache stores weather data in cache
func (r *CacheRepository) SetCache(locationKey, dataType, weatherData string, expiresAt time.Time) error {
	query := `INSERT OR REPLACE INTO weather_cache (location_key, data_type, weather_data, expires_at) 
			  VALUES (?, ?, ?, ?)`
	
	_, err := r.db.conn.Exec(query, locationKey, dataType, weatherData, expiresAt)
	if err != nil {
		return fmt.Errorf("failed to set cache: %w", err)
	}

	return nil
}

// GetCache retrieves weather data from cache
func (r *CacheRepository) GetCache(locationKey, dataType string) (*models.WeatherCache, error) {
	query := `SELECT id, location_key, data_type, weather_data, expires_at, created_at 
			  FROM weather_cache WHERE location_key = ? AND data_type = ? AND expires_at > CURRENT_TIMESTAMP`
	
	cache := &models.WeatherCache{}
	
	err := r.db.conn.QueryRow(query, locationKey, dataType).Scan(
		&cache.ID, &cache.LocationKey, &cache.DataType, &cache.WeatherData,
		&cache.ExpiresAt, &cache.CreatedAt,
	)
	
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("cache not found or expired")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get cache: %w", err)
	}

	return cache, nil
}

// DeleteExpiredCache removes all expired cache entries
func (r *CacheRepository) DeleteExpiredCache() error {
	query := `DELETE FROM weather_cache WHERE expires_at < CURRENT_TIMESTAMP`
	result, err := r.db.conn.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to delete expired cache: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected > 0 {
		log.Printf("Deleted %d expired cache entries", rowsAffected)
	}

	return nil
}