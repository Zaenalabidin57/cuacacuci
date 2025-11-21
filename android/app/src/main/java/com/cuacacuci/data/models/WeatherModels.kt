package com.cuacacuci.data.models

import com.google.gson.annotations.SerializedName

data class WeatherResponse(
    @SerializedName("coord")
    val coordinates: Coordinates,
    @SerializedName("weather")
    val weather: List<Weather>,
    @SerializedName("main")
    val main: MainWeatherData,
    @SerializedName("wind")
    val wind: Wind,
    @SerializedName("clouds")
    val clouds: Clouds,
    @SerializedName("dt")
    val timestamp: Long,
    @SerializedName("sys")
    val sys: SystemData,
    @SerializedName("timezone")
    val timezone: Int,
    @SerializedName("id")
    val cityId: Int,
    @SerializedName("name")
    val cityName: String,
    @SerializedName("cod")
    val responseCode: Int
)

data class Coordinates(
    @SerializedName("lon")
    val longitude: Double,
    @SerializedName("lat")
    val latitude: Double
)

data class Weather(
    @SerializedName("id")
    val id: Int,
    @SerializedName("main")
    val main: String,
    @SerializedName("description")
    val description: String,
    @SerializedName("icon")
    val icon: String
)

data class MainWeatherData(
    @SerializedName("temp")
    val temperature: Double,
    @SerializedName("feels_like")
    val feelsLike: Double,
    @SerializedName("temp_min")
    val tempMin: Double,
    @SerializedName("temp_max")
    val tempMax: Double,
    @SerializedName("pressure")
    val pressure: Int,
    @SerializedName("humidity")
    val humidity: Int
)

data class Wind(
    @SerializedName("speed")
    val speed: Double,
    @SerializedName("deg")
    val direction: Int,
    @SerializedName("gust")
    val gust: Double? = null
)

data class Clouds(
    @SerializedName("all")
    val cloudiness: Int
)

data class SystemData(
    @SerializedName("type")
    val type: Int? = null,
    @SerializedName("id")
    val id: Int? = null,
    @SerializedName("country")
    val country: String,
    @SerializedName("sunrise")
    val sunrise: Long,
    @SerializedName("sunset")
    val sunset: Long
)

data class ForecastResponse(
    @SerializedName("cod")
    val responseCode: String,
    @SerializedName("message")
    val message: Int,
    @SerializedName("cnt")
    val count: Int,
    @SerializedName("list")
    val forecasts: List<ForecastItem>,
    @SerializedName("city")
    val city: ForecastCity
)

data class ForecastItem(
    @SerializedName("dt")
    val timestamp: Long,
    @SerializedName("main")
    val main: MainWeatherData,
    @SerializedName("weather")
    val weather: List<Weather>,
    @SerializedName("clouds")
    val clouds: Clouds,
    @SerializedName("wind")
    val wind: Wind,
    @SerializedName("visibility")
    val visibility: Int,
    @SerializedName("pop")
    val precipitationProbability: Double,
    @SerializedName("dt_txt")
    val dateText: String
)

data class ForecastCity(
    @SerializedName("id")
    val id: Int,
    @SerializedName("name")
    val name: String,
    @SerializedName("coord")
    val coordinates: Coordinates,
    @SerializedName("country")
    val country: String,
    @SerializedName("population")
    val population: Int,
    @SerializedName("timezone")
    val timezone: Int,
    @SerializedName("sunrise")
    val sunrise: Long,
    @SerializedName("sunset")
    val sunset: Long
)

data class DryingScoreResponse(
    @SerializedName("score")
    val score: Int,
    @SerializedName("classification")
    val classification: String,
    @SerializedName("factors")
    val factors: DryingFactors,
    @SerializedName("recommendation")
    val recommendation: String
)

data class DryingFactors(
    @SerializedName("sunshine_hours")
    val sunshineHours: Double,
    @SerializedName("cloud_coverage")
    val cloudCoverage: Double,
    @SerializedName("precipitation")
    val precipitation: Double,
    @SerializedName("wind_speed")
    val windSpeed: Double,
    @SerializedName("humidity")
    val humidity: Double
)

data class Location(
    val name: String,
    val latitude: Double,
    val longitude: Double,
    val isDefault: Boolean = false
)