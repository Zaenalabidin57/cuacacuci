package com.cuacacuci.ui.screens

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.navigation.NavController
import com.cuacacuci.ui.components.WeatherChart
import com.cuacacuci.ui.components.DryingScoreChart

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun ForecastScreen(navController: NavController) {
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("7-Day Forecast") },
                navigationIcon = {
                    IconButton(onClick = { navController.navigateUp() }) {
                        Icon(Icons.Default.ArrowBack, contentDescription = "Back")
                    }
                }
            )
        },
        bottomBar = {
            NavigationBar {
                NavigationBarItem(
                    icon = { Icon(Icons.Default.Home, contentDescription = "Dashboard") },
                    label = { Text("Dashboard") },
                    selected = false,
                    onClick = { navController.navigate("dashboard") }
                )
                NavigationBarItem(
                    icon = { Icon(Icons.Default.CalendarToday, contentDescription = "Forecast") },
                    label = { Text("Forecast") },
                    selected = true,
                    onClick = { }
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
        LazyColumn(
            modifier = Modifier
                .fillMaxSize()
                .padding(paddingValues)
                .padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp)
        ) {
            item {
                Text(
                    text = "Extended Forecast",
                    style = MaterialTheme.typography.headlineMedium,
                    fontWeight = FontWeight.Bold
                )
            }

            item {
                // Temperature trend chart
                WeatherChart(
                    data = getTemperatureChartData(),
                    title = "Temperature Trend (°C)"
                )
            }

            item {
                // Drying scores chart
                DryingScoreChart(
                    scores = getDryingScores(),
                    labels = getDayLabels()
                )
            }

            items(getDetailedForecastData()) { dayForecast ->
                DetailedForecastCard(dayForecast = dayForecast)
            }
        }
    }
}

@Composable
private fun DetailedForecastCard(dayForecast: DetailedDayForecast) {
    Card(
        modifier = Modifier.fillMaxWidth()
    ) {
        Column(
            modifier = Modifier.padding(16.dp)
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Column {
                    Text(
                        text = dayForecast.day,
                        style = MaterialTheme.typography.titleLarge,
                        fontWeight = FontWeight.Bold
                    )
                    Text(
                        text = dayForecast.date,
                        style = MaterialTheme.typography.bodyMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                }
                Row(
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Icon(
                        imageVector = dayForecast.icon,
                        contentDescription = dayForecast.condition,
                        modifier = Modifier.size(32.dp)
                    )
                    Spacer(modifier = Modifier.width(8.dp))
                    Text(
                        text = "${dayForecast.highTemp}° / ${dayForecast.lowTemp}°",
                        style = MaterialTheme.typography.titleMedium
                    )
                }
            }

            Spacer(modifier = Modifier.height(12.dp))

            Text(
                text = dayForecast.condition,
                style = MaterialTheme.typography.bodyLarge
            )

            Spacer(modifier = Modifier.height(8.dp))

            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween
            ) {
                Column {
                    Text(
                        text = "Drying Score",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                    Text(
                        text = "${dayForecast.dryingScore}/100",
                        style = MaterialTheme.typography.bodyMedium,
                        fontWeight = FontWeight.Bold
                    )
                }
                Column {
                    Text(
                        text = "Wind",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                    Text(
                        text = "${dayForecast.windSpeed} km/h",
                        style = MaterialTheme.typography.bodyMedium
                    )
                }
                Column {
                    Text(
                        text = "Humidity",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                    Text(
                        text = "${dayForecast.humidity}%",
                        style = MaterialTheme.typography.bodyMedium
                    )
                }
                Column {
                    Text(
                        text = "Rain Chance",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                    Text(
                        text = "${dayForecast.rainChance}%",
                        style = MaterialTheme.typography.bodyMedium
                    )
                }
            }
        }
    }
}

data class DetailedDayForecast(
    val day: String,
    val date: String,
    val highTemp: Int,
    val lowTemp: Int,
    val condition: String,
    val icon: androidx.compose.ui.graphics.vector.ImageVector,
    val dryingScore: Int,
    val windSpeed: Int,
    val humidity: Int,
    val rainChance: Int
)

private fun getDetailedForecastData(): List<DetailedDayForecast> {
    return listOf(
        DetailedDayForecast(
            "Monday", "Nov 25", 30, 22, "Sunny", Icons.Default.WbSunny, 85, 12, 65, 10
        ),
        DetailedDayForecast(
            "Tuesday", "Nov 26", 28, 21, "Partly Cloudy", Icons.Default.Cloud, 72, 15, 70, 20
        ),
        DetailedDayForecast(
            "Wednesday", "Nov 27", 26, 20, "Cloudy", Icons.Default.Cloud, 58, 18, 75, 30
        ),
        DetailedDayForecast(
            "Thursday", "Nov 28", 25, 19, "Rainy", Icons.Default.Graining, 25, 22, 85, 80
        ),
        DetailedDayForecast(
            "Friday", "Nov 29", 27, 20, "Partly Cloudy", Icons.Default.Cloud, 68, 16, 72, 25
        ),
        DetailedDayForecast(
            "Saturday", "Nov 30", 29, 22, "Sunny", Icons.Default.WbSunny, 82, 14, 68, 15
        ),
        DetailedDayForecast(
            "Sunday", "Dec 1", 31, 23, "Sunny", Icons.Default.WbSunny, 90, 10, 60, 5
        )
    )
}

private fun getTemperatureChartData(): List<com.cuacacuci.ui.components.ChartDataPoint> {
    return listOf(
        com.cuacacuci.ui.components.ChartDataPoint("Mon", 30f, androidx.compose.ui.Color.Red),
        com.cuacacuci.ui.components.ChartDataPoint("Tue", 28f, androidx.compose.ui.Color.Red),
        com.cuacacuci.ui.components.ChartDataPoint("Wed", 26f, androidx.compose.ui.Color.Red),
        com.cuacacuci.ui.components.ChartDataPoint("Thu", 25f, androidx.compose.ui.Color.Red),
        com.cuacacuci.ui.components.ChartDataPoint("Fri", 27f, androidx.compose.ui.Color.Red),
        com.cuacacuci.ui.components.ChartDataPoint("Sat", 29f, androidx.compose.ui.Color.Red),
        com.cuacacuci.ui.components.ChartDataPoint("Sun", 31f, androidx.compose.ui.Color.Red)
    )
}

private fun getDryingScores(): List<Int> {
    return listOf(85, 72, 58, 25, 68, 82, 90)
}

private fun getDayLabels(): List<String> {
    return listOf("Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun")
}