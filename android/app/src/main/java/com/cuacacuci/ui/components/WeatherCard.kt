package com.cuacacuci.ui.components

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.*
import androidx.compose.material3.*
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.cuacacuci.ui.theme.*

@Composable
fun WeatherCard(
    day: String,
    highTemp: Int,
    lowTemp: Int,
    condition: String,
    icon: androidx.compose.ui.graphics.vector.ImageVector,
    score: Int
) {
    Card(
        modifier = Modifier
            .width(120.dp)
            .height(160.dp),
        shape = RoundedCornerShape(16.dp),
        colors = CardDefaults.cardColors(
            containerColor = when {
                score >= 80 -> ExcellentGreen.copy(alpha = 0.1f)
                score >= 60 -> GoodLightGreen.copy(alpha = 0.1f)
                score >= 40 -> FairOrange.copy(alpha = 0.1f)
                score >= 20 -> PoorRed.copy(alpha = 0.1f)
                else -> BadDarkRed.copy(alpha = 0.1f)
            }
        )
    ) {
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(12.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.SpaceBetween
        ) {
            Text(
                text = day,
                style = MaterialTheme.typography.titleSmall,
                fontWeight = FontWeight.Bold
            )
            
            Icon(
                imageVector = icon,
                contentDescription = condition,
                modifier = Modifier.size(32.dp),
                tint = when {
                    condition.contains("Sunny") -> SunnyYellow
                    condition.contains("Cloudy") -> CloudyBlue
                    condition.contains("Rain") -> RainyGray
                    else -> MaterialTheme.colorScheme.onSurface
                }
            )
            
            Text(
                text = "$highTemp°",
                style = MaterialTheme.typography.titleMedium,
                fontWeight = FontWeight.Bold
            )
            Text(
                text = "$lowTemp°",
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant
            )
            
            DryingScoreIndicator(score = score, size = 24.dp)
        }
    }
}

@Composable
fun DryingScore(score: Int) {
    Row(
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.SpaceBetween,
        modifier = Modifier.fillMaxWidth()
    ) {
        Column(modifier = Modifier.weight(1f)) {
            Text(
                text = "Drying Score",
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant
            )
            Text(
                text = "$score/100",
                style = MaterialTheme.typography.headlineSmall,
                fontWeight = FontWeight.Bold,
                color = when {
                    score >= 80 -> ExcellentGreen
                    score >= 60 -> GoodLightGreen
                    score >= 40 -> FairOrange
                    score >= 20 -> PoorRed
                    else -> BadDarkRed
                }
            )
        }
        
        DryingScoreIndicator(score = score, size = 48.dp)
    }
}

@Composable
fun DryingScoreIndicator(
    score: Int,
    size: androidx.compose.ui.unit.Dp
) {
    Box(
        modifier = Modifier.size(size),
        contentAlignment = Alignment.Center
    ) {
        // Background circle
        Box(
            modifier = Modifier
                .size(size)
                .clip(androidx.compose.foundation.shape.CircleShape)
                .background(Color.LightGray.copy(alpha = 0.3f))
        )
        
        // Progress arc
        androidx.compose.foundation.Canvas(
            modifier = Modifier.size(size)
        ) {
            val strokeWidth = size.value * 0.15f
            val sweepAngle = (score.toFloat() / 100f) * 360f
            
            drawArc(
                color = when {
                    score >= 80 -> ExcellentGreen
                    score >= 60 -> GoodLightGreen
                    score >= 40 -> FairOrange
                    score >= 20 -> PoorRed
                    else -> BadDarkRed
                },
                startAngle = -90f,
                sweepAngle = sweepAngle,
                useCenter = false,
                style = androidx.compose.ui.graphics.draw.Stroke(
                    width = strokeWidth.toPx(),
                    cap = androidx.compose.ui.graphics.draw.StrokeCap.Round
                )
            )
        }
        
        // Score text
        Text(
            text = "$score",
            fontSize = (size.value * 0.35).sp,
            fontWeight = FontWeight.Bold,
            color = when {
                score >= 80 -> ExcellentGreen
                score >= 60 -> GoodLightGreen
                score >= 40 -> FairOrange
                score >= 20 -> PoorRed
                else -> BadDarkRed
            }
        )
    }
}