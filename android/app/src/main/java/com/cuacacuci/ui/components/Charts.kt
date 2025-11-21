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
import androidx.compose.ui.unit.dp
import com.cuacacuci.ui.theme.*

@Composable
fun WeatherChart(
    data: List<ChartDataPoint>,
    modifier: Modifier = Modifier,
    title: String = "Weather Forecast"
) {
    Card(
        modifier = modifier.fillMaxWidth()
    ) {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .padding(16.dp)
        ) {
            Text(
                text = title,
                style = MaterialTheme.typography.titleMedium,
                fontWeight = FontWeight.Bold
            )
            
            Spacer(modifier = Modifier.height(16.dp))
            
            Canvas(
                modifier = Modifier
                    .fillMaxWidth()
                    .height(200.dp)
            ) {
                val canvasWidth = size.width
                val canvasHeight = size.height
                val padding = 16.dp.toPx()
                
                // Draw axes
                drawLine(
                    color = Color.Gray,
                    start = androidx.compose.ui.geometry.Offset(padding, canvasHeight - padding),
                    end = androidx.compose.ui.geometry.Offset(canvasWidth - padding, canvasHeight - padding),
                    strokeWidth = 1.dp.toPx()
                )
                
                drawLine(
                    color = Color.Gray,
                    start = androidx.compose.ui.geometry.Offset(padding, padding),
                    end = androidx.compose.ui.geometry.Offset(padding, canvasHeight - padding),
                    strokeWidth = 1.dp.toPx()
                )
                
                if (data.isNotEmpty()) {
                    val maxValue = data.maxOf { it.value }
                    val minValue = data.minOf { it.value }
                    val valueRange = maxValue - minValue
                    val xStep = (canvasWidth - 2 * padding) / (data.size - 1)
                    val yScale = (canvasHeight - 2 * padding) / valueRange
                    
                    // Draw data points and lines
                    val points = data.mapIndexed { index, dataPoint ->
                        val x = padding + index * xStep
                        val y = canvasHeight - padding - ((dataPoint.value - minValue) * yScale)
                        androidx.compose.ui.geometry.Offset(x, y)
                    }
                    
                    // Draw line
                    for (i in 0 until points.size - 1) {
                        drawLine(
                            color = data[i].color,
                            start = points[i],
                            end = points[i + 1],
                            strokeWidth = 2.dp.toPx()
                        )
                    }
                    
                    // Draw points
                    points.forEach { point ->
                        drawCircle(
                            color = SunnyYellow,
                            radius = 4.dp.toPx(),
                            center = point
                        )
                    }
                }
            }
            
            Spacer(modifier = Modifier.height(16.dp))
            
            // Legend
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceEvenly
            ) {
                data.forEach { dataPoint ->
                    Row(
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.spacedBy(4.dp)
                    ) {
                        Canvas(modifier = Modifier.size(12.dp)) {
                            drawCircle(
                                color = dataPoint.color,
                                radius = size.minDimension / 2
                            )
                        }
                        Text(
                            text = dataPoint.label,
                            style = MaterialTheme.typography.bodySmall
                        )
                    }
                }
            }
        }
    }
}

@Composable
fun DryingScoreChart(
    scores: List<Int>,
    labels: List<String>,
    modifier: Modifier = Modifier
) {
    Card(
        modifier = modifier.fillMaxWidth()
    ) {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .padding(16.dp)
        ) {
            Text(
                text = "7-Day Drying Scores",
                style = MaterialTheme.typography.titleMedium,
                fontWeight = FontWeight.Bold
            )
            
            Spacer(modifier = Modifier.height(16.dp))
            
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceEvenly
            ) {
                scores.forEachIndexed { index, score ->
                    Column(
                        horizontalAlignment = Alignment.CenterHorizontally,
                        modifier = Modifier.weight(1f)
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
                                val strokeWidth = 3.dp.toPx()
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
                                fontSize = 10.sp,
                                fontWeight = FontWeight.Bold,
                                color = getScoreColor(score)
                            )
                        }
                        
                        Text(
                            text = labels[index],
                            style = MaterialTheme.typography.bodySmall,
                            modifier = Modifier.padding(top = 4.dp)
                        )
                    }
                }
            }
        }
    }
}

data class ChartDataPoint(
    val label: String,
    val value: Float,
    val color: Color
)

private fun getScoreColor(score: Int): Color {
    return when {
        score >= 80 -> ExcellentGreen
        score >= 60 -> GoodLightGreen
        score >= 40 -> FairOrange
        score >= 20 -> PoorRed
        else -> BadDarkRed
    }
}