package com.cuacacuci.data.database

import android.content.Context
import androidx.room.*
import com.cuacacuci.data.models.*
import com.google.gson.Gson
import dagger.Module
import dagger.Provides
import dagger.hilt.InstallIn
import dagger.hilt.android.qualifiers.ApplicationContext
import dagger.hilt.components.SingletonComponent
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map
import javax.inject.Inject
import javax.inject.Singleton

@Singleton
class WeatherCacheManager @Inject constructor(
    private val weatherCacheDao: WeatherCacheDao,
    private val gson: Gson
) {
    
    suspend fun cacheWeatherData(locationKey: String, weatherData: WeatherResponse) {
        val json = gson.toJson(weatherData)
        val currentTime = System.currentTimeMillis()
        val expiryTime = currentTime + (30 * 60 * 1000) // 30 minutes
        
        val cacheEntity = WeatherCacheEntity(
            locationKey = locationKey,
            weatherData = json,
            timestamp = currentTime,
            expiryTime = expiryTime
        )
        
        weatherCacheDao.cacheWeather(cacheEntity)
    }
    
    suspend fun getCachedWeatherData(locationKey: String): WeatherResponse? {
        val currentTime = System.currentTimeMillis()
        val cached = weatherCacheDao.getWeatherCache(locationKey, currentTime)
        return cached?.let { gson.fromJson(it.weatherData, WeatherResponse::class.java) }
    }
    
    suspend fun cacheForecastData(locationKey: String, forecastData: ForecastResponse) {
        val json = gson.toJson(forecastData)
        val currentTime = System.currentTimeMillis()
        val expiryTime = currentTime + (2 * 60 * 60 * 1000) // 2 hours
        
        val cacheEntity = ForecastCacheEntity(
            locationKey = locationKey,
            forecastData = json,
            timestamp = currentTime,
            expiryTime = expiryTime
        )
        
        weatherCacheDao.cacheForecast(cacheEntity)
    }
    
    suspend fun getCachedForecastData(locationKey: String): ForecastResponse? {
        val currentTime = System.currentTimeMillis()
        val cached = weatherCacheDao.getForecastCache(locationKey, currentTime)
        return cached?.let { gson.fromJson(it.forecastData, ForecastResponse::class.java) }
    }
    
    suspend fun cacheDryingScore(locationKey: String, dryingScore: DryingScoreResponse) {
        val currentTime = System.currentTimeMillis()
        val expiryTime = currentTime + (30 * 60 * 1000) // 30 minutes
        
        val cacheEntity = DryingScoreCacheEntity(
            locationKey = locationKey,
            score = dryingScore.score,
            classification = dryingScore.classification,
            recommendation = dryingScore.recommendation,
            timestamp = currentTime,
            expiryTime = expiryTime
        )
        
        weatherCacheDao.cacheDryingScore(cacheEntity)
    }
    
    suspend fun getCachedDryingScore(locationKey: String): DryingScoreResponse? {
        val currentTime = System.currentTimeMillis()
        val cached = weatherCacheDao.getDryingScoreCache(locationKey, currentTime)
        return cached?.let {
            DryingScoreResponse(
                score = it.score,
                classification = it.classification,
                factors = DryingFactors(0.0, 0.0, 0.0, 0.0, 0.0), // Simplified for cache
                recommendation = it.recommendation
            )
        }
    }
    
    suspend fun cleanExpiredCache() {
        val currentTime = System.currentTimeMillis()
        weatherCacheDao.cleanExpiredWeatherCache(currentTime)
        weatherCacheDao.cleanExpiredForecastCache(currentTime)
        weatherCacheDao.cleanExpiredDryingScoreCache(currentTime)
    }
}

@Singleton
class LocationManager @Inject constructor(
    private val locationDao: LocationDao
) {
    
    fun getAllLocations(): Flow<List<Location>> {
        return locationDao.getAllLocations().map { entities ->
            entities.map { it.toLocation() }
        }
    }
    
    suspend fun getDefaultLocation(): Location? {
        return locationDao.getDefaultLocation()?.toLocation()
    }
    
    suspend fun addLocation(location: Location) {
        val entity = SavedLocationEntity(
            name = location.name,
            latitude = location.latitude,
            longitude = location.longitude,
            isDefault = location.isDefault
        )
        
        if (location.isDefault) {
            locationDao.clearDefaultLocation()
        }
        
        locationDao.insertLocation(entity)
    }
    
    suspend fun updateLocation(location: Location) {
        val existingEntity = locationDao.getLocationById(location.id)
        if (existingEntity != null) {
            val updatedEntity = existingEntity.copy(
                name = location.name,
                latitude = location.latitude,
                longitude = location.longitude,
                isDefault = location.isDefault
            )
            
            if (location.isDefault) {
                locationDao.clearDefaultLocation()
            }
            
            locationDao.updateLocation(updatedEntity)
        }
    }
    
    suspend fun deleteLocation(locationId: String) {
        locationDao.getLocationById(locationId)?.let { entity ->
            locationDao.deleteLocation(entity)
        }
    }
    
    suspend fun setDefaultLocation(locationId: String) {
        locationDao.clearDefaultLocation()
        locationDao.setDefaultLocation(locationId)
    }
}

@Singleton
class UserPreferencesManager @Inject constructor(
    private val userPreferencesDao: UserPreferencesDao
) {
    
    suspend fun setTemperatureUnit(unit: String) {
        val preference = UserPreferencesEntity("temperature_unit", unit)
        userPreferencesDao.setPreference(preference)
    }
    
    suspend fun getTemperatureUnit(): String {
        return userPreferencesDao.getPreference("temperature_unit")?.value ?: "metric"
    }
    
    suspend fun setWindTolerance(tolerance: String) {
        val preference = UserPreferencesEntity("wind_tolerance", tolerance)
        userPreferencesDao.setPreference(preference)
    }
    
    suspend fun getWindTolerance(): String {
        return userPreferencesDao.getPreference("wind_tolerance")?.value ?: "medium"
    }
    
    suspend fun setCloudThreshold(threshold: Int) {
        val preference = UserPreferencesEntity("cloud_threshold", threshold.toString())
        userPreferencesDao.setPreference(preference)
    }
    
    suspend fun getCloudThreshold(): Int {
        return userPreferencesDao.getPreference("cloud_threshold")?.value?.toIntOrNull() ?: 30
    }
    
    suspend fun setNotificationEnabled(enabled: Boolean) {
        val preference = UserPreferencesEntity("notifications_enabled", enabled.toString())
        userPreferencesDao.setPreference(preference)
    }
    
    suspend fun isNotificationEnabled(): Boolean {
        return userPreferencesDao.getPreference("notifications_enabled")?.value?.toBoolean() ?: true
    }
    
    suspend fun setOptimalDaysNotificationEnabled(enabled: Boolean) {
        val preference = UserPreferencesEntity("optimal_days_notification", enabled.toString())
        userPreferencesDao.setPreference(preference)
    }
    
    suspend fun isOptimalDaysNotificationEnabled(): Boolean {
        return userPreferencesDao.getPreference("optimal_days_notification")?.value?.toBoolean() ?: true
    }
}

private fun SavedLocationEntity.toLocation(): Location {
    return Location(
        id = this.id,
        name = this.name,
        latitude = this.latitude,
        longitude = this.longitude,
        isDefault = this.isDefault
    )
}

@Module
@InstallIn(SingletonComponent::class)
object DatabaseModule {
    
    @Provides
    @Singleton
    fun provideAppDatabase(@ApplicationContext context: Context): AppDatabase {
        return Room.databaseBuilder(
            context,
            AppDatabase::class.java,
            "cuacacuci_database"
        )
        .addMigrations(MIGRATION_1_2)
        .fallbackToDestructiveMigration() // For development - remove in production
        .build()
    }
    
    @Provides
    fun provideWeatherCacheDao(database: AppDatabase): WeatherCacheDao = database.weatherCacheDao()
    
    @Provides
    fun provideLocationDao(database: AppDatabase): LocationDao = database.locationDao()
    
    @Provides
    fun provideUserPreferencesDao(database: AppDatabase): UserPreferencesDao = database.userPreferencesDao()
}