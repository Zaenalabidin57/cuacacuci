package com.cuacacuci.data.database

import androidx.room.*
import androidx.room.migration.Migration
import androidx.sqlite.db.SupportSQLiteDatabase
import com.cuacacuci.data.models.Location
import kotlinx.coroutines.flow.Flow

@Entity(tableName = "weather_cache")
data class WeatherCacheEntity(
    @PrimaryKey val locationKey: String,
    val weatherData: String, // JSON string
    val timestamp: Long,
    val expiryTime: Long
)

@Entity(tableName = "forecast_cache")
data class ForecastCacheEntity(
    @PrimaryKey val locationKey: String,
    val forecastData: String, // JSON string
    val timestamp: Long,
    val expiryTime: Long
)

@Entity(tableName = "drying_score_cache")
data class DryingScoreCacheEntity(
    @PrimaryKey val locationKey: String,
    val score: Int,
    val classification: String,
    val recommendation: String,
    val timestamp: Long,
    val expiryTime: Long
)

@Entity(tableName = "saved_locations")
data class SavedLocationEntity(
    @PrimaryKey val id: String = java.util.UUID.randomUUID().toString(),
    val name: String,
    val latitude: Double,
    val longitude: Double,
    val isDefault: Boolean,
    val createdAt: Long = System.currentTimeMillis()
)

@Entity(tableName = "user_preferences")
data class UserPreferencesEntity(
    @PrimaryKey val key: String,
    val value: String
)

@Dao
interface WeatherCacheDao {
    @Query("SELECT * FROM weather_cache WHERE locationKey = :locationKey AND expiryTime > :currentTime")
    suspend fun getWeatherCache(locationKey: String, currentTime: Long): WeatherCacheEntity?
    
    @Insert(onConflict = OnConflictStrategy.REPLACE)
    suspend fun cacheWeather(weatherCache: WeatherCacheEntity)
    
    @Query("DELETE FROM weather_cache WHERE expiryTime < :currentTime")
    suspend fun cleanExpiredWeatherCache(currentTime: Long)
    
    @Query("SELECT * FROM forecast_cache WHERE locationKey = :locationKey AND expiryTime > :currentTime")
    suspend fun getForecastCache(locationKey: String, currentTime: Long): ForecastCacheEntity?
    
    @Insert(onConflict = OnConflictStrategy.REPLACE)
    suspend fun cacheForecast(forecastCache: ForecastCacheEntity)
    
    @Query("DELETE FROM forecast_cache WHERE expiryTime < :currentTime")
    suspend fun cleanExpiredForecastCache(currentTime: Long)
    
    @Query("SELECT * FROM drying_score_cache WHERE locationKey = :locationKey AND expiryTime > :currentTime")
    suspend fun getDryingScoreCache(locationKey: String, currentTime: Long): DryingScoreCacheEntity?
    
    @Insert(onConflict = OnConflictStrategy.REPLACE)
    suspend fun cacheDryingScore(dryingScoreCache: DryingScoreCacheEntity)
    
    @Query("DELETE FROM drying_score_cache WHERE expiryTime < :currentTime")
    suspend fun cleanExpiredDryingScoreCache(currentTime: Long)
}

@Dao
interface LocationDao {
    @Query("SELECT * FROM saved_locations ORDER BY isDefault DESC, name ASC")
    fun getAllLocations(): Flow<List<SavedLocationEntity>>
    
    @Query("SELECT * FROM saved_locations WHERE isDefault = 1 LIMIT 1")
    suspend fun getDefaultLocation(): SavedLocationEntity?
    
    @Query("SELECT * FROM saved_locations WHERE id = :id")
    suspend fun getLocationById(id: String): SavedLocationEntity?
    
    @Insert(onConflict = OnConflictStrategy.REPLACE)
    suspend fun insertLocation(location: SavedLocationEntity)
    
    @Update
    suspend fun updateLocation(location: SavedLocationEntity)
    
    @Delete
    suspend fun deleteLocation(location: SavedLocationEntity)
    
    @Query("UPDATE saved_locations SET isDefault = 0 WHERE isDefault = 1")
    suspend fun clearDefaultLocation()
    
    @Query("UPDATE saved_locations SET isDefault = 1 WHERE id = :id")
    suspend fun setDefaultLocation(id: String)
}

@Dao
interface UserPreferencesDao {
    @Query("SELECT * FROM user_preferences WHERE key = :key")
    suspend fun getPreference(key: String): UserPreferencesEntity?
    
    @Query("SELECT * FROM user_preferences")
    suspend fun getAllPreferences(): List<UserPreferencesEntity>
    
    @Insert(onConflict = OnConflictStrategy.REPLACE)
    suspend fun setPreference(preference: UserPreferencesEntity)
    
    @Delete
    suspend fun deletePreference(preference: UserPreferencesEntity)
    
    @Query("DELETE FROM user_preferences WHERE key = :key")
    suspend fun deletePreferenceByKey(key: String)
}

@Database(
    entities = [
        WeatherCacheEntity::class,
        ForecastCacheEntity::class,
        DryingScoreCacheEntity::class,
        SavedLocationEntity::class,
        UserPreferencesEntity::class
    ],
    version = 1,
    exportSchema = false
)
@TypeConverters(Converters::class)
abstract class AppDatabase : RoomDatabase() {
    abstract fun weatherCacheDao(): WeatherCacheDao
    abstract fun locationDao(): LocationDao
    abstract fun userPreferencesDao(): UserPreferencesDao
}

class Converters {
    @TypeConverter
    fun fromTimestamp(value: Long?): java.util.Date? {
        return value?.let { java.util.Date(it) }
    }
    
    @TypeConverter
    fun dateToTimestamp(date: java.util.Date?): Long? {
        return date?.time
    }
}

// Database migrations
val MIGRATION_1_2 = object : Migration(1, 2) {
    override fun migrate(database: SupportSQLiteDatabase) {
        // Add new columns or tables as needed
        // This is a placeholder for future migrations
    }
}