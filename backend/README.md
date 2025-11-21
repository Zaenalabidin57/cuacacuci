# Weather Clothes Drying Forecast App - Backend

A Go REST API backend for the weather-based clothes drying forecast application.

## Features

- Weather data integration with OpenWeatherMap API
- Clothes drying optimization algorithm
- User authentication and preferences
- SQLite database for data persistence
- RESTful API endpoints
- JWT-based authentication
- Weather data caching

## Setup

### Prerequisites
- Go 1.21+
- SQLite 3+

### Installation

1. Clone the repository and navigate to the backend directory:
```bash
cd backend
```

2. Install dependencies:
```bash
go mod download
```

3. Set up environment variables:
```bash
cp .env.example .env
# Edit .env with your configuration
```

4. Create data directory:
```bash
mkdir -p data
```

5. Run the server:
```bash
go run main.go
```

## Environment Variables

- `PORT`: Server port (default: 8080)
- `DATABASE_PATH`: SQLite database file path (default: ./data/weather_drying_app.db)
- `OPENWEATHER_API_KEY`: OpenWeatherMap API key (required)
- `JWT_SECRET`: JWT signing secret (change in production)
- `CACHE_DURATION_MINUTES`: Weather cache duration in minutes (default: 30)

## API Endpoints

### Weather
- `GET /api/weather/current/:location` - Get current weather
- `GET /api/weather/forecast/:location` - Get weather forecast
- `GET /api/weather/hourly/:location` - Get hourly forecast

### Drying Scores
- `GET /api/drying/score/:location` - Get current drying score
- `GET /api/drying/recommendations/:location` - Get drying recommendations
- `GET /api/drying/best-times/:location` - Get best drying times

### Authentication
- `POST /api/auth/register` - User registration
- `POST /api/auth/login` - User login
- `GET /api/user/preferences` - Get user preferences (protected)
- `PUT /api/user/preferences` - Update user preferences (protected)

### Health
- `GET /health` - Health check endpoint

## Database Schema

The application uses SQLite with the following tables:
- `users` - User accounts
- `user_preferences` - User preferences and settings
- `weather_cache` - Cached weather data
- `drying_scores` - Calculated drying scores
- `user_locations` - Saved user locations

## Development

### Building
```bash
go build -o cuacacuci main.go
```

### Testing
```bash
go test ./...
```

### Database Migrations
The database schema is automatically created when the application starts.

## License

MIT License