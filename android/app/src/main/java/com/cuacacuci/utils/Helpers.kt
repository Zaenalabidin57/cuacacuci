package com.cuacacuci.utils

import android.content.Context
import android.location.LocationManager
import com.cuacacuci.data.models.Location
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow

object LocationManager {
    
    private val _currentLocation = MutableStateFlow<Location?>(null)
    val currentLocation: Flow<Location?> = _currentLocation.asStateFlow()
    
    private val _savedLocations = MutableStateFlow<List<Location>>(emptyList())
    val savedLocations: Flow<List<Location>> = _savedLocations.asStateFlow()
    
    fun updateCurrentLocation(location: android.location.Location) {
        _currentLocation.value = location
    }
    
    fun addSavedLocation(location: Location) {
        val current = _savedLocations.value.toMutableList()
        current.add(location)
        _savedLocations.value = current
    }
    
    fun removeSavedLocation(location: Location) {
        val current = _savedLocations.value.toMutableList()
        current.remove(location)
        _savedLocations.value = current
    }
    
    fun setDefaultLocation(location: Location) {
        val current = _savedLocations.value.map { 
            it.copy(isDefault = it.name == location.name) 
        }
        _savedLocations.value = current
    }
    
    fun getDefaultLocation(): Location? {
        return _savedLocations.value.find { it.isDefault }
    }
    
    fun isLocationEnabled(context: Context): Boolean {
        val locationManager = context.getSystemService(Context.LOCATION_SERVICE) as LocationManager
        return locationManager.isProviderEnabled(LocationManager.GPS_PROVIDER) ||
               locationManager.isProviderEnabled(LocationManager.NETWORK_PROVIDER)
    }
}

object WeatherUtils {
    
    fun getWeatherIcon(weatherCondition: String): String {
        return when (weatherCondition.lowercase()) {
            "clear", "clear sky" -> "01d"
            "few clouds" -> "02d"
            "scattered clouds" -> "03d"
            "broken clouds", "overcast clouds" -> "04d"
            "shower rain", "rain" -> "09d"
            "rain and drizzle", "light intensity drizzle" -> "10d"
            "thunderstorm" -> "11d"
            "snow" -> "13d"
            "mist", "fog", "haze" -> "50d"
            else -> "01d"
        }
    }
    
    fun getDryingScoreColor(score: Int): String {
        return when {
            score >= 80 -> "#4CAF50" // Green
            score >= 60 -> "#8BC34A" // Light Green
            score >= 40 -> "#FF9800" // Orange
            score >= 20 -> "#F44336" // Red
            else -> "#D32F2F" // Dark Red
        }
    }
    
    fun getDryingScoreClassification(score: Int): String {
        return when {
            score >= 80 -> "Excellent"
            score >= 60 -> "Good"
            score >= 40 -> "Fair"
            score >= 20 -> "Poor"
            else -> "Bad"
        }
    }
    
    fun getDryingRecommendation(score: Int): String {
        return when {
            score >= 80 -> "Perfect conditions for drying clothes today!"
            score >= 60 -> "Good conditions for drying clothes."
            score >= 40 -> "Fair conditions, consider waiting for better weather."
            score >= 20 -> "Poor conditions, not recommended for drying."
            else -> "Bad conditions, avoid outdoor drying today."
        }
    }
    
    fun formatTemperature(temp: Double, unit: String = "metric"): String {
        return if (unit == "metric") {
            "${temp.toInt()}°C"
        } else {
            "${((temp * 9/5) + 32).toInt()}°F"
        }
    }
    
    fun formatWindSpeed(speed: Double, unit: String = "metric"): String {
        return if (unit == "metric") {
            "${speed.toInt()} km/h"
        } else {
            "${(speed * 0.621371).toInt()} mph"
        }
    }
    
    fun getWindDirection(degrees: Int): String {
        val directions = arrayOf("N", "NNE", "NE", "ENE", "E", "ESE", "SE", "SSE", "S", "SSW", "SW", "WSW", "W", "WNW", "NW", "NNW")
        val index = ((degrees + 11.25) / 22.5).toInt() % 16
        return directions[index]
    }
}

object DateUtils {
    
    fun getDayOfWeek(timestamp: Long): String {
        val date = java.util.Date(timestamp * 1000)
        val calendar = java.util.Calendar.getInstance()
        calendar.time = date
        val days = arrayOf("Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat")
        return days[calendar.get(java.util.Calendar.DAY_OF_WEEK) - 1]
    }
    
    fun getFormattedDate(timestamp: Long): String {
        val date = java.util.Date(timestamp * 1000)
        val format = java.text.SimpleDateFormat("MMM dd", java.util.Locale.getDefault())
        return format.format(date)
    }
    
    fun getFormattedTime(timestamp: Long): String {
        val date = java.util.Date(timestamp * 1000)
        val format = java.text.SimpleDateFormat("HH:mm", java.util.Locale.getDefault())
        return format.format(date)
    }
    
    fun isToday(timestamp: Long): Boolean {
        val today = java.util.Calendar.getInstance()
        val date = java.util.Calendar.getInstance()
        date.time = java.util.Date(timestamp * 1000)
        
        return today.get(java.util.Calendar.YEAR) == date.get(java.util.Calendar.YEAR) &&
               today.get(java.util.Calendar.DAY_OF_YEAR) == date.get(java.util.Calendar.DAY_OF_YEAR)
    }
}