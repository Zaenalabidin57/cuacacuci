package com.cuacacuci.ui.screens

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.navigation.NavController
import com.cuacacuci.ui.components.WeatherCard
import com.cuacacuci.ui.components.DryingScore
import com.cuacacuci.ui.theme.*

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun DashboardScreen(navController: NavController) {
    var currentLocation by remember { mutableStateOf("Jakarta, Indonesia") }
    var currentTemp by remember { mutableStateOf(28) }
    var currentCondition by remember { mutableStateOf("Partly Cloudy") }
    var dryingScore by remember { mutableStateOf(75) }
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("CuacaCuci") },
                actions = {
                    IconButton(onClick = { navController.navigate("locations") }) {
                        Icon(Icons.Default.LocationOn, contentDescription = "Locations")
                    }
                    IconButton(onClick = { navController.navigate("settings") }) {
                        Icon(Icons.Default.Settings, contentDescription = "Settings")
                    }
                }
            )
        },
        bottomBar = {
            NavigationBar {
                NavigationBarItem(
                    icon = { Icon(Icons.Default.Home, contentDescription = "Dashboard") },
                    label = { Text("Dashboard") },
                    selected = true,
                    onClick = { }
                )
                NavigationBarItem(
                    icon = { Icon(Icons.Default.CalendarToday, contentDescription = "Forecast") },
                    label = { Text("Forecast") },
                    selected = false,
                    onClick = { navController.navigate("forecast") }
                )
                NavigationBarItem(
                    icon = { Icon(Icons.Default.LocationOn, contentDescription = "Locations") },
                    label = { Text("Locations") },
                    selected = false,
                    onClick = { navController.navigate("locations") }
                )
                NavigationBarItem(
                    icon = { Icon(Icons.Default.Settings, contentDescription = "Settings") },
                    label = { Text("Settings") },
                    selected = false,
                    onClick = { navController.navigate("settings") }
                )
            }
        }
    ) { paddingValues ->
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(paddingValues)
                .padding(16.dp)
        ) {
            // Location and current weather
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Column {
                    Text(
                        text = currentLocation,
                        style = MaterialTheme.typography.headlineSmall,
                        fontWeight = FontWeight.Bold
                    )
                    Text(
                        text = "Updated 5 min ago",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                }
                Text(
                    text = "$currentTemp°C",
                    style = MaterialTheme.typography.headlineLarge,
                    fontWeight = FontWeight.Bold
                )
            }
            
            Spacer(modifier = Modifier.height(8.dp))
            
            Text(
                text = currentCondition,
                style = MaterialTheme.typography.bodyLarge,
                color = MaterialTheme.colorScheme.onSurfaceVariant
            )
            
            Spacer(modifier = Modifier.height(24.dp))
            
            // Today's drying recommendation
            Card(
                modifier = Modifier.fillMaxWidth(),
                colors = CardDefaults.cardColors(
                    containerColor = when {
                        dryingScore >= 80 -> ExcellentGreen
                        dryingScore >= 60 -> GoodLightGreen
                        dryingScore >= 40 -> FairOrange
                        dryingScore >= 20 -> PoorRed
                        else -> BadDarkRed
                    }.copy(alpha = 0.1f)
                )
            ) {
                Column(
                    modifier = Modifier.padding(16.dp)
                ) {
                    Text(
                        text = "Today's Drying Recommendation",
                        style = MaterialTheme.typography.titleMedium,
                        fontWeight = FontWeight.Bold
                    )
                    Spacer(modifier = Modifier.height(8.dp))
                    DryingScore(score = dryingScore)
                    Spacer(modifier = Modifier.height(8.dp))
                    Text(
                        text = when {
                            dryingScore >= 80 -> "Excellent conditions for drying clothes!"
                            dryingScore >= 60 -> "Good conditions for drying clothes."
                            dryingScore >= 40 -> "Fair conditions, consider waiting for better weather."
                            dryingScore >= 20 -> "Poor conditions, not recommended for drying."
                            else -> "Bad conditions, avoid outdoor drying today."
                        },
                        style = MaterialTheme.typography.bodyMedium
                    )
                }
            }
            
            Spacer(modifier = Modifier.height(24.dp))
            
            // 7-day forecast preview
            Text(
                text = "7-Day Forecast",
                style = MaterialTheme.typography.titleLarge,
                fontWeight = FontWeight.Bold
            )
            
            Spacer(modifier = Modifier.height(16.dp))
            
            LazyRow(
                horizontalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                items(getSampleForecastData()) { dayForecast ->
                    WeatherCard(
                        day = dayForecast.day,
                        highTemp = dayForecast.highTemp,
                        lowTemp = dayForecast.lowTemp,
                        condition = dayForecast.condition,
                        icon = dayForecast.icon,
                        score = dayForecast.score
                    )
                }
            }
        }
    }
}

data class DayForecast(
    val day: String,
    val highTemp: Int,
    val lowTemp: Int,
    val condition: String,
    val icon: androidx.compose.ui.graphics.vector.ImageVector,
    val score: Int
)

private fun getSampleForecastData(): List<DayForecast> {
    return listOf(
        DayForecast("Mon", 30, 22, "Sunny", Icons.Default.WbSunny, 85),
        DayForecast("Tue", 28, 21, "Partly Cloudy", Icons.Default.Cloud, 72),
        DayForecast("Wed", 26, 20, "Cloudy", Icons.Default.Cloud, 58),
        DayForecast("Thu", 25, 19, "Rainy", Icons.Default.Graining, 25),
        DayForecast("Fri", 27, 20, "Partly Cloudy", Icons.Default.Cloud, 68),
        DayForecast("Sat", 29, 22, "Sunny", Icons.Default.WbSunny, 82),
        DayForecast("Sun", 31, 23, "Sunny", Icons.Default.WbSunny, 90)
    )
}