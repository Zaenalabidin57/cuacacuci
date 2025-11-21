package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"cuacacuci/api"
)

type WeatherService struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

func NewWeatherService(apiKey, baseURL string) *WeatherService {
	return &WeatherService{
		apiKey:  apiKey,
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type OpenWeatherCurrentResponse struct {
	Coord struct {
		Lon float64 `json:"lon"`
		Lat float64 `json:"lat"`
	} `json:"coord"`
	Weather []struct {
		ID          int    `json:"id"`
		Main        string `json:"main"`
		Description string `json:"description"`
		Icon        string `json:"icon"`
	} `json:"weather"`
	Base string `json:"base"`
	Main struct {
		Temp      float64 `json:"temp"`
		FeelsLike float64 `json:"feels_like"`
		TempMin   float64 `json:"temp_min"`
		TempMax   float64 `json:"temp_max"`
		Pressure  int     `json:"pressure"`
		Humidity  int     `json:"humidity"`
	} `json:"main"`
	Visibility int `json:"visibility"`
	Wind struct {
		Speed float64 `json:"speed"`
		Deg   int     `json:"deg"`
	} `json:"wind"`
	Clouds struct {
		All int `json:"all"`
	} `json:"clouds"`
	DT  int `json:"dt"`
	Sys struct {
		Type    int    `json:"type"`
		ID      int    `json:"id"`
		Country string `json:"country"`
		Sunrise int    `json:"sunrise"`
		Sunset  int    `json:"sunset"`
	} `json:"sys"`
	Timezone int    `json:"timezone"`
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Cod      int    `json:"cod"`
}

type OpenWeatherForecastResponse struct {
	Cod     string `json:"cod"`
	Message int    `json:"message"`
	Cnt     int    `json:"cnt"`
	List    []struct {
		DT   int `json:"dt"`
		Main struct {
			Temp      float64 `json:"temp"`
			FeelsLike float64 `json:"feels_like"`
			TempMin   float64 `json:"temp_min"`
			TempMax   float64 `json:"temp_max"`
			Pressure  int     `json:"pressure"`
			SeaLevel  int     `json:"sea_level"`
			GrndLevel int     `json:"grnd_level"`
			Humidity  int     `json:"humidity"`
			TempKf    float64 `json:"temp_kf"`
		} `json:"main"`
		Weather []struct {
			ID          int    `json:"id"`
			Main        string `json:"main"`
			Description string `json:"description"`
			Icon        string `json:"icon"`
		} `json:"weather"`
		Clouds struct {
			All int `json:"all"`
		} `json:"clouds"`
		Wind struct {
			Speed float64 `json:"speed"`
			Deg   int     `json:"deg"`
			Gust  float64 `json:"gust"`
		} `json:"wind"`
		Visibility int    `json:"visibility"`
		Pop        float64 `json:"pop"`
		Rain       struct {
			ThreeH float64 `json:"3h"`
		} `json:"rain"`
		Snow struct {
			ThreeH float64 `json:"3h"`
		} `json:"snow"`
		Sys struct {
			Pod string `json:"pod"`
		} `json:"sys"`
		DtTxt string `json:"dt_txt"`
	} `json:"list"`
	City struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Coord struct {
			Lat float64 `json:"lat"`
			Lon float64 `json:"lon"`
		} `json:"coord"`
		Country    string `json:"country"`
		Population int    `json:"population"`
		Timezone   int    `json:"timezone"`
		Sunrise    int    `json:"sunrise"`
		Sunset     int    `json:"sunset"`
	} `json:"city"`
}

func (ws *WeatherService) GetCurrentWeather(lat, lon float64) (*api.WeatherData, error) {
	url := fmt.Sprintf("%s/weather?lat=%f&lon=%f&appid=%s&units=metric", ws.baseURL, lat, lon, ws.apiKey)
	
	resp, err := ws.httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var owResp OpenWeatherCurrentResponse
	if err := json.Unmarshal(body, &owResp); err != nil {
		return nil, err
	}

	return ws.convertCurrentResponse(&owResp), nil
}

func (ws *WeatherService) GetForecast(lat, lon float64) (*api.WeatherData, error) {
	url := fmt.Sprintf("%s/forecast?lat=%f&lon=%f&appid=%s&units=metric", ws.baseURL, lat, lon, ws.apiKey)
	
	resp, err := ws.httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var owResp OpenWeatherForecastResponse
	if err := json.Unmarshal(body, &owResp); err != nil {
		return nil, err
	}

	return ws.convertForecastResponse(&owResp), nil
}

func (ws *WeatherService) convertCurrentResponse(owResp *OpenWeatherCurrentResponse) *api.WeatherData {
	weather := &api.WeatherData{
		Location: api.Location{
			Name:      owResp.Name,
			Country:   owResp.Sys.Country,
			Latitude:  owResp.Coord.Lat,
			Longitude: owResp.Coord.Lon,
		},
		Current: api.CurrentWeather{
			Temperature:   owResp.Main.Temp,
			FeelsLike:     owResp.Main.FeelsLike,
			Humidity:      owResp.Main.Humidity,
			Pressure:      owResp.Main.Pressure,
			WindSpeed:     owResp.Wind.Speed,
			WindDirection: owResp.Wind.Deg,
			CloudCoverage: owResp.Clouds.All,
			Visibility:    owResp.Visibility,
			Sunrise:       time.Unix(int64(owResp.Sys.Sunrise), 0),
			Sunset:        time.Unix(int64(owResp.Sys.Sunset), 0),
		},
		Timestamp: time.Now(),
	}

	if len(owResp.Weather) > 0 {
		weather.Current.Condition = owResp.Weather[0].Description
		weather.Current.Icon = owResp.Weather[0].Icon
	}

	return weather
}

func (ws *WeatherService) convertForecastResponse(owResp *OpenWeatherForecastResponse) *api.WeatherData {
	weather := &api.WeatherData{
		Location: api.Location{
			Name:      owResp.City.Name,
			Country:   owResp.City.Country,
			Latitude:  owResp.City.Coord.Lat,
			Longitude: owResp.City.Coord.Lon,
		},
		Forecast: make([]api.ForecastDay, 0),
		Hourly:   make([]api.HourlyData, 0),
		Timestamp: time.Now(),
	}

	// Group forecast data by date
	dailyData := make(map[string][]api.HourlyData)
	
	for _, item := range owResp.List {
		timestamp := time.Unix(int64(item.DT), 0)
		dateKey := timestamp.Format("2006-01-02")
		
		hourly := api.HourlyData{
			Timestamp:     timestamp,
			Temperature:   item.Main.Temp,
			FeelsLike:     item.Main.FeelsLike,
			Humidity:      item.Main.Humidity,
			WindSpeed:     item.Wind.Speed,
			CloudCoverage: item.Clouds.All,
			Precipitation: item.Pop * 100, // Convert probability to percentage
		}

		if len(item.Weather) > 0 {
			hourly.Condition = item.Weather[0].Description
			hourly.Icon = item.Weather[0].Icon
		}

		dailyData[dateKey] = append(dailyData[dateKey], hourly)
		weather.Hourly = append(weather.Hourly, hourly)
	}

	// Convert daily data to forecast days
	for date, hourlyData := range dailyData {
		if len(hourlyData) == 0 {
			continue
		}

		parsedDate, _ := time.Parse("2006-01-02", date)
		
		var minTemp, maxTemp = hourlyData[0].Temperature, hourlyData[0].Temperature
		var avgHumidity, avgWindSpeed, avgCloudCoverage, totalPrecip float64
		var condition string
		
		for _, hour := range hourlyData {
			if hour.Temperature < minTemp {
				minTemp = hour.Temperature
			}
			if hour.Temperature > maxTemp {
				maxTemp = hour.Temperature
			}
			avgHumidity += float64(hour.Humidity)
			avgWindSpeed += hour.WindSpeed
			avgCloudCoverage += float64(hour.CloudCoverage)
			totalPrecip += hour.Precipitation
			if condition == "" {
				condition = hour.Condition
			}
		}

		count := float64(len(hourlyData))
		avgHumidity /= count
		avgWindSpeed /= count
		avgCloudCoverage /= count

		forecastDay := api.ForecastDay{
			Date:          parsedDate,
			Temperature:   api.Temperature{Min: minTemp, Max: maxTemp},
			Humidity:      int(avgHumidity),
			WindSpeed:     avgWindSpeed,
			CloudCoverage: int(avgCloudCoverage),
			Precipitation: totalPrecip / count,
			Condition:     condition,
		}

		if len(hourlyData) > 0 {
			forecastDay.Icon = hourlyData[0].Icon
		}

		weather.Forecast = append(weather.Forecast, forecastDay)
	}

	return weather
}