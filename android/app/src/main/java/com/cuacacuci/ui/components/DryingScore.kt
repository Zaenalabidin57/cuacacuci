package com.cuacacuci.ui.components

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.cuacacuci.ui.theme.*

@Composable
fun DryingScore(
    score: Int,
    modifier: Modifier = Modifier
) {
    Card(
        modifier = modifier.fillMaxWidth()
    ) {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .padding(16.dp),
            horizontalAlignment = Alignment.CenterHorizontally
        ) {
            Text(
                text = "Drying Score",
                style = MaterialTheme.typography.titleMedium,
                fontWeight = FontWeight.Bold
            )
            
            Spacer(modifier = Modifier.height(16.dp))
            
            Box(
                modifier = Modifier.size(120.dp),
                contentAlignment = Alignment.Center
            ) {
                // Background circle
                Canvas(modifier = Modifier.size(120.dp)) {
                    drawCircle(
                        color = Color.LightGray.copy(alpha = 0.3f),
                        radius = size.minDimension / 2
                    )
                }
                
                // Progress arc
                Canvas(modifier = Modifier.size(120.dp)) {
                    val strokeWidth = 12.dp.toPx()
                    val sweepAngle = (score.toFloat() / 100f) * 360f
                    
                    drawArc(
                        color = getScoreColor(score),
                        startAngle = -90f,
                        sweepAngle = sweepAngle,
                        useCenter = false,
                        style = Stroke(width = strokeWidth)
                    )
                }
                
                // Score text
                Column(
                    horizontalAlignment = Alignment.CenterHorizontally
                ) {
                    Text(
                        text = "$score",
                        fontSize = 32.sp,
                        fontWeight = FontWeight.Bold,
                        color = getScoreColor(score)
                    )
                    Text(
                        text = "/100",
                        fontSize = 14.sp,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                }
            }
            
            Spacer(modifier = Modifier.height(16.dp))
            
            Text(
                text = getScoreDescription(score),
                style = MaterialTheme.typography.bodyLarge,
                textAlign = TextAlign.Center,
                fontWeight = FontWeight.Medium,
                color = getScoreColor(score)
            )
        }
    }
}

@Composable
fun DryingScoreCompact(
    score: Int,
    modifier: Modifier = Modifier
) {
    Row(
        modifier = modifier,
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(8.dp)
    ) {
        Box(
            modifier = Modifier.size(40.dp),
            contentAlignment = Alignment.Center
        ) {
            Canvas(modifier = Modifier.size(40.dp)) {
                drawCircle(
                    color = Color.LightGray.copy(alpha = 0.3f),
                    radius = size.minDimension / 2
                )
            }
            
            Canvas(modifier = Modifier.size(40.dp)) {
                val strokeWidth = 4.dp.toPx()
                val sweepAngle = (score.toFloat() / 100f) * 360f
                
                drawArc(
                    color = getScoreColor(score),
                    startAngle = -90f,
                    sweepAngle = sweepAngle,
                    useCenter = false,
                    style = Stroke(width = strokeWidth)
                )
            }
            
            Text(
                text = "$score",
                fontSize = 12.sp,
                fontWeight = FontWeight.Bold,
                color = getScoreColor(score)
            )
        }
        
        Column {
            Text(
                text = "Drying Score",
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant
            )
            Text(
                text = getScoreDescription(score),
                style = MaterialTheme.typography.bodySmall,
                fontWeight = FontWeight.Medium,
                color = getScoreColor(score)
            )
        }
    }
}

private fun getScoreColor(score: Int): Color {
    return when {
        score >= 80 -> ExcellentGreen
        score >= 60 -> GoodLightGreen
        score >= 40 -> FairOrange
        score >= 20 -> PoorRed
        else -> BadDarkRed
    }
}

private fun getScoreDescription(score: Int): String {
    return when {
        score >= 80 -> "Excellent - Perfect conditions!"
        score >= 60 -> "Good - Great for drying"
        score >= 40 -> "Fair - Acceptable conditions"
        score >= 20 -> "Poor - Not recommended"
        else -> "Bad - Avoid outdoor drying"
    }
}