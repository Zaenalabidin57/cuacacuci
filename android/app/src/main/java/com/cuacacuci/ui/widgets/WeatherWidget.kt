package com.cuacacuci.ui.widgets

import android.content.Context
import android.graphics.Color
import android.text.SpannableString
import android.text.style.ForegroundColorSpan
import android.text.style.RelativeSizeSpan
import androidx.compose.runtime.collectAsState
import androidx.compose.ui.graphics.toArgb
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.glance.GlanceId
import androidx.glance.GlanceModifier
import androidx.glance.GlanceTheme
import androidx.glance.ImageProvider
import androidx.glance.action.ActionParameters
import androidx.glance.action.clickable
import androidx.glance.appwidget.GlanceAppWidget
import androidx.glance.appwidget.GlanceAppWidgetReceiver
import androidx.glance.appwidget.SizeMode
import androidx.glance.appwidget.components.Scaffold
import androidx.glance.appwidget.components.TitleBar
import androidx.glance.appwidget.provideContent
import androidx.glance.background
import androidx.glance.layout.Alignment
import androidx.glance.layout.Box
import androidx.glance.layout.Column
import androidx.glance.layout.Row
import androidx.glance.layout.Spacer
import androidx.glance.layout.fillMaxSize
import androidx.glance.layout.fillMaxWidth
import androidx.glance.layout.height
import androidx.glance.layout.padding
import androidx.glance.layout.size
import androidx.glance.layout.width
import androidx.glance.text.FontWeight
import androidx.glance.text.Text
import androidx.glance.text.TextAlign
import androidx.glance.text.TextStyle
import androidx.glance.unit.ColorProvider
import com.cuacacuci.R
import com.cuacacuci.data.models.WeatherResponse
import com.cuacacuci.data.repository.WeatherRepository
import com.cuacacuci.utils.WeatherUtils
import dagger.hilt.android.AndroidEntryPoint
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import javax.inject.Inject
import javax.inject.Singleton

@Singleton
class WidgetDataManager @Inject constructor(
    private val weatherRepository: WeatherRepository
) {
    private val _currentWeather = MutableStateFlow<WeatherResponse?>(null)
    val currentWeather: StateFlow<WeatherResponse?> = _currentWeather
    
    private val _dryingScore = MutableStateFlow(0)
    val dryingScore: StateFlow<Int> = _dryingScore
    
    suspend fun updateWidgetData() {
        // Get default location or current location
        val location = weatherRepository.getDefaultLocation()
        if (location != null) {
            weatherRepository.getCurrentWeather(location.latitude, location.longitude)
                .onSuccess { weather ->
                    _currentWeather.value = weather
                    
                    // Calculate drying score (this would normally come from API)
                    val score = calculateDryingScore(weather)
                    _dryingScore.value = score
                }
        }
    }
    
    private fun calculateDryingScore(weather: WeatherResponse): Int {
        var score = 100
        
        // Weather condition impact
        val condition = weather.weather.firstOrNull()?.main?.lowercase() ?: ""
        when {
            condition.contains("rain") || condition.contains("storm") -> score -= 60
            condition.contains("cloud") -> score -= 30
            condition.contains("clear") -> score += 10
        }
        
        // Temperature impact (optimal: 20-30°C)
        val temp = weather.main.temperature
        when {
            temp < 15 -> score -= 20
            temp > 35 -> score -= 15
            temp in 20.0..30.0 -> score += 5
        }
        
        // Humidity impact (lower is better)
        val humidity = weather.main.humidity
        when {
            humidity > 80 -> score -= 25
            humidity > 60 -> score -= 10
            humidity < 40 -> score += 5
        }
        
        // Wind impact (moderate wind is good)
        val windSpeed = weather.wind.speed
        when {
            windSpeed > 20 -> score -= 15 // Too windy
            windSpeed in 5.0..15.0 -> score += 10 // Good wind
            windSpeed < 2 -> score -= 5 // No wind
        }
        
        return score.coerceIn(0, 100)
    }
}

class WeatherWidget : GlanceAppWidget() {
    
    override val sizeMode = SizeMode.Exact
    
    override suspend fun provideGlance(context: Context, id: GlanceId) {
        provideContent {
            GlanceTheme {
                WeatherWidgetContent()
            }
        }
    }
}

@Composable
private fun WeatherWidgetContent() {
    val weather = WidgetDataManager.currentWeather.collectAsState(initial = null).value
    val dryingScore = WidgetDataManager.dryingScore.collectAsState(initial = 0).value
    
    Scaffold(
        titleBar = {
            TitleBar(
                startIcon = ImageProvider(R.drawable.ic_launcher_foreground),
                title = "CuacaCuci",
                textColor = ColorProvider(GlanceTheme.colors.onPrimary),
                iconColor = ColorProvider(GlanceTheme.colors.onPrimary)
            )
        },
        modifier = GlanceModifier
            .fillMaxSize()
            .background(GlanceTheme.colors.primary)
    ) {
        if (weather != null) {
            Column(
                modifier = GlanceModifier
                    .fillMaxSize()
                    .padding(8.dp),
                verticalAlignment = Alignment.Vertical.CenterVertically,
                horizontalAlignment = Alignment.Horizontal.CenterHorizontally
            ) {
                // Location
                Text(
                    text = weather.cityName,
                    style = TextStyle(
                        color = ColorProvider(GlanceTheme.colors.onPrimary),
                        fontSize = 14.sp,
                        fontWeight = FontWeight.Medium
                    ),
                    modifier = GlanceModifier.fillMaxWidth(),
                    textAlign = TextAlign.Center
                )
                
                Spacer(modifier = GlanceModifier.height(4.dp))
                
                // Temperature
                Text(
                    text = "${weather.main.temperature.toInt()}°C",
                    style = TextStyle(
                        color = ColorProvider(GlanceTheme.colors.onPrimary),
                        fontSize = 24.sp,
                        fontWeight = FontWeight.Bold
                    )
                )
                
                // Weather condition
                Text(
                    text = weather.weather.firstOrNull()?.description?.replaceFirstChar { it.uppercase() } ?: "",
                    style = TextStyle(
                        color = ColorProvider(GlanceTheme.colors.onPrimaryVariant),
                        fontSize = 12.sp
                    )
                )
                
                Spacer(modifier = GlanceModifier.height(8.dp))
                
                // Drying Score
                DryingScoreWidget(dryingScore)
                
                Spacer(modifier = GlanceModifier.height(8.dp))
                
                // Recommendation
                Text(
                    text = WeatherUtils.getDryingRecommendation(dryingScore),
                    style = TextStyle(
                        color = ColorProvider(GlanceTheme.colors.onPrimary),
                        fontSize = 10.sp
                    ),
                    textAlign = TextAlign.Center,
                    maxLines = 2
                )
            }
        } else {
            Column(
                modifier = GlanceModifier
                    .fillMaxSize()
                    .padding(16.dp),
                verticalAlignment = Alignment.Vertical.CenterVertically,
                horizontalAlignment = Alignment.Horizontal.CenterHorizontally
            ) {
                Text(
                    text = "Loading weather data...",
                    style = TextStyle(
                        color = ColorProvider(GlanceTheme.colors.onPrimary),
                        fontSize = 14.sp
                    )
                )
            }
        }
    }
}

@Composable
private fun DryingScoreWidget(score: Int) {
    val color = when {
        score >= 80 -> ColorProvider(Color.parseColor("#4CAF50"))
        score >= 60 -> ColorProvider(Color.parseColor("#8BC34A"))
        score >= 40 -> ColorProvider(Color.parseColor("#FF9800"))
        score >= 20 -> ColorProvider(Color.parseColor("#F44336"))
        else -> ColorProvider(Color.parseColor("#D32F2F"))
    }
    
    Column(
        horizontalAlignment = Alignment.Horizontal.CenterHorizontally
    ) {
        Text(
            text = "Drying Score",
            style = TextStyle(
                color = ColorProvider(GlanceTheme.colors.onPrimaryVariant),
                fontSize = 10.sp
            )
        )
        
        Row(
            verticalAlignment = Alignment.Vertical.CenterVertically
        ) {
            Text(
                text = "$score",
                style = TextStyle(
                    color = color,
                    fontSize = 18.sp,
                    fontWeight = FontWeight.Bold
                )
            )
            Text(
                text = "/100",
                style = TextStyle(
                    color = ColorProvider(GlanceTheme.colors.onPrimaryVariant),
                    fontSize = 12.sp
                )
            )
        }
        
        Text(
            text = WeatherUtils.getDryingScoreClassification(score),
            style = TextStyle(
                color = color,
                fontSize = 10.sp,
                fontWeight = FontWeight.Medium
            )
        )
    }
}

class WeatherWidgetReceiver : GlanceAppWidgetReceiver() {
    override val glanceAppWidget: GlanceAppWidget = WeatherWidget()
}