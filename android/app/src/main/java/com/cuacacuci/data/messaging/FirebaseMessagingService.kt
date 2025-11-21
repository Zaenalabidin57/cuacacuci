package com.cuacacuci.data.messaging

import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.os.Build
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import com.cuacacuci.MainActivity
import com.cuacacuci.R
import com.cuacacuci.utils.WeatherUtils
import com.google.firebase.messaging.FirebaseMessagingService
import com.google.firebase.messaging.RemoteMessage
import dagger.hilt.android.AndroidEntryPoint
import javax.inject.Inject

@AndroidEntryPoint
class FirebaseMessagingService : FirebaseMessagingService() {
    
    @Inject
    lateinit var notificationManager: NotificationManager
    
    override fun onMessageReceived(remoteMessage: RemoteMessage) {
        remoteMessage.data?.let { data ->
            handleNotificationData(data)
        }
        
        remoteMessage.notification?.let { notification ->
            showNotification(
                title = notification.title ?: "CuacaCuci",
                body = notification.body ?: "New weather update available"
            )
        }
    }
    
    override fun onNewToken(token: String) {
        // Send token to your server for targeted notifications
        // This would typically be done via an API call
    }
    
    private fun handleNotificationData(data: Map<String, String>) {
        val type = data["type"] ?: return
        
        when (type) {
            "optimal_drying_day" -> {
                val score = data["score"]?.toIntOrNull() ?: return
                val location = data["location"] ?: return
                showOptimalDryingNotification(score, location)
            }
            "weather_change" -> {
                val change = data["change"] ?: return
                showWeatherChangeNotification(change)
            }
            "morning_forecast" -> {
                val score = data["score"]?.toIntOrNull() ?: return
                val high = data["high_temp"] ?: return
                val low = data["low_temp"] ?: return
                showMorningForecastNotification(score, high, low)
            }
        }
    }
    
    private fun showOptimalDryingNotification(score: Int, location: String) {
        val title = "Perfect Drying Conditions! ☀️"
        val body = when {
            score >= 80 -> "Excellent drying conditions today in $location! Perfect for doing laundry."
            score >= 60 -> "Good drying conditions today in $location. Great time for laundry!"
            else -> return
        }
        
        showNotification(title, body, "optimal_drying")
    }
    
    private fun showWeatherChangeNotification(change: String) {
        val title = "Weather Update ⚠️"
        val body = "Weather conditions have changed: $change"
        showNotification(title, body, "weather_change")
    }
    
    private fun showMorningForecastNotification(score: Int, high: String, low: String) {
        val title = "Good Morning! 🌤️"
        val recommendation = WeatherUtils.getDryingRecommendation(score)
        val body = "Today: $high°/$low°. $recommendation"
        showNotification(title, body, "morning_forecast")
    }
    
    private fun showNotification(title: String, body: String, channelId: String) {
        createNotificationChannel(channelId)
        
        val intent = Intent(this, MainActivity::class.java).apply {
            flags = Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TASK
        }
        
        val pendingIntent = PendingIntent.getActivity(
            this, 0, intent,
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
        )
        
        val notificationBuilder = NotificationCompat.Builder(this, channelId)
            .setSmallIcon(R.drawable.ic_launcher_foreground) // You'll need to add this drawable
            .setContentTitle(title)
            .setContentText(body)
            .setPriority(NotificationCompat.PRIORITY_DEFAULT)
            .setContentIntent(pendingIntent)
            .setAutoCancel(true)
            .setStyle(NotificationCompat.BigTextStyle().bigText(body))
        
        try {
            notificationManager.notify(System.currentTimeMillis().toInt(), notificationBuilder.build())
        } catch (e: SecurityException) {
            // Handle case where notification permission is not granted
        }
    }
    
    private fun createNotificationChannel(channelId: String) {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            val channel = when (channelId) {
                "optimal_drying" -> NotificationChannel(
                    "optimal_drying",
                    "Optimal Drying Days",
                    NotificationManager.IMPORTANCE_HIGH
                ).apply {
                    description = "Notifications for optimal clothes drying conditions"
                    enableVibration(true)
                    enableLights(true)
                }
                "weather_change" -> NotificationChannel(
                    "weather_change",
                    "Weather Changes",
                    NotificationManager.IMPORTANCE_DEFAULT
                ).apply {
                    description = "Notifications for significant weather changes"
                }
                "morning_forecast" -> NotificationChannel(
                    "morning_forecast",
                    "Morning Forecast",
                    NotificationManager.IMPORTANCE_DEFAULT
                ).apply {
                    description = "Daily morning weather forecast"
                }
                else -> NotificationChannel(
                    "default",
                    "Default",
                    NotificationManager.IMPORTANCE_DEFAULT
                )
            }
            
            notificationManager.createNotificationChannel(channel)
        }
    }
}

class NotificationManager @Inject constructor(
    private val context: Context
) {
    private val notificationManager = NotificationManagerCompat.from(context)
    
    fun hasNotificationPermission(): Boolean {
        return if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            notificationManager.areNotificationsEnabled()
        } else {
            true // Permissions are granted at install time for older versions
        }
    }
    
    fun getNotificationPermissionRequest(): Array<String> {
        return if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            arrayOf(android.Manifest.permission.POST_NOTIFICATIONS)
        } else {
            emptyArray()
        }
    }
    
    fun scheduleOptimalDryingNotification(
        score: Int,
        location: String,
        delayMillis: Long = 0
    ) {
        // This would typically use WorkManager for scheduling
        // For now, we'll just show the notification immediately
        if (score >= 60) {
            // Implementation would go here
        }
    }
}