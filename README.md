# Weather Clothes Drying Forecast App

A mobile weather application that helps users identify optimal days for drying clothes outdoors. The app analyzes weather data to provide intelligent recommendations based on sunshine, cloud coverage, precipitation, wind speed, and humidity.

## Features

- 🌤️ **Smart Drying Scores**: AI-powered algorithm that calculates optimal drying conditions (0-100 scale)
- 📱 **Native Android App**: Built with Lynx.js for smooth, native performance
- 🌍 **Location Support**: GPS auto-detection and manual location management
- 🔔 **Push Notifications**: Alerts for optimal drying days and weather changes
- 📊 **Detailed Forecasts**: 7-day forecast with hourly breakdowns and interactive charts
- 🏠 **Home Screen Widgets**: Quick weather check without opening the app
- 📴 **Offline Mode**: Cached data for when you're without internet
- ⚙️ **Personalized Preferences**: Customizable drying tolerance and notification settings

## Technology Stack

- **Backend**: Go (Golang) with Gin framework
- **Frontend**: Lynx.js for native Android development
- **Database**: SQLite for simplicity and portability
- **Weather API**: OpenWeatherMap API
- **Authentication**: JWT-based authentication

## Quick Start

### Prerequisites

- Go 1.21+
- Node.js 18+
- Android Studio
- SQLite 3+
- OpenWeatherMap API key (free)

### 1. Get OpenWeatherMap API Key

1. Sign up at [OpenWeatherMap](https://openweathermap.org/api)
2. Get your free API key
3. Note: Free tier allows 1000 calls/day, which is perfect for this app

### 2. Backend Setup

```bash
# Clone the repository
git clone <repository-url>
cd weather-drying-app

# Navigate to backend
cd backend

# Install Go dependencies
go mod download

# Set up environment variables
cp .env.example .env
```

Edit `.env` file with your configuration:
```bash
# Server Configuration
PORT=8080
HOST=localhost

# Database Configuration
DATABASE_URL=./weather_drying_app.db
DATABASE_PATH=./data/weather_drying_app.db

# External APIs
OPENWEATHER_API_KEY=your_openweather_api_key_here
OPENWEATHER_BASE_URL=https://api.openweathermap.org/data/2.5

# JWT Configuration
JWT_SECRET=your_jwt_secret_key_here
JWT_EXPIRY_HOURS=24

# App Configuration
CACHE_DURATION_MINUTES=30
RATE_LIMIT_REQUESTS=100
RATE_LIMIT_WINDOW_MINUTES=15
```

```bash
# Create data directory and initialize database
mkdir -p data
go run main.go --migrate

# Start the backend server
go run main.go
```

The backend will start on `http://localhost:8080`

### 3. Frontend Setup

```bash
# Navigate to frontend (from project root)
cd frontend

# Install Node.js dependencies
npm install

# Configure Android development environment
npx lynx setup android

# Start development server
npm run dev
```

### 4. Build and Run Android App

```bash
# Build for Android
npm run build:android

# Install on connected device/emulator
npm run install:android

# Or run directly in development mode
npm run android:dev
```

## Development Workflow

### Backend Development

```bash
# Run with live reload (using air)
air

# Run tests
go test ./...

# Run specific test
go test ./services/weather

# Build for production
go build -o weather-drying-api main.go

# Run with migration
go run main.go --migrate
```

### Frontend Development

```bash
# Development server with hot reload
npm run dev

# Build for production
npm run build

# Build specifically for Android
npm run build:android

# Run tests
npm test

# Lint code
npm run lint

# Format code
npm run format
```

## API Documentation

### Authentication Endpoints

```bash
# Register new user
POST /api/auth/register
Content-Type: application/json
{
  "email": "user@example.com",
  "password": "password123",
  "name": "John Doe"
}

# Login
POST /api/auth/login
Content-Type: application/json
{
  "email": "user@example.com",
  "password": "password123"
}
```

### Weather Endpoints

```bash
# Get current weather
GET /api/weather/current/:location
Authorization: Bearer <jwt_token>

# Get 7-day forecast
GET /api/weather/forecast/:location
Authorization: Bearer <jwt_token>

# Get hourly forecast (48 hours)
GET /api/weather/hourly/:location
Authorization: Bearer <jwt_token>
```

### Drying Score Endpoints

```bash
# Get drying score for today
GET /api/drying/score/:location
Authorization: Bearer <jwt_token>

# Get drying recommendations for 7 days
GET /api/drying/recommendations/:location
Authorization: Bearer <jwt_token>

# Get best drying time windows
GET /api/drying/best-times/:location
Authorization: Bearer <jwt_token>
```

## Database Schema

### Users Table
```sql
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

### User Preferences Table
```sql
CREATE TABLE user_preferences (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    units VARCHAR(10) DEFAULT 'metric',
    temperature_min REAL DEFAULT 15.0,
    temperature_max REAL DEFAULT 30.0,
    wind_tolerance VARCHAR(10) DEFAULT 'medium',
    cloud_threshold INTEGER DEFAULT 30,
    notifications_enabled BOOLEAN DEFAULT 1,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id)
);
```

### Weather Cache Table
```sql
CREATE TABLE weather_cache (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    location_key VARCHAR(255) NOT NULL,
    data_type VARCHAR(50) NOT NULL, -- 'current', 'forecast', 'hourly'
    weather_data TEXT NOT NULL, -- JSON data
    expires_at DATETIME NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(location_key, data_type)
);
```

## Drying Score Algorithm

The drying score is calculated using weighted factors:

- **Sunshine Hours**: 40% weight
- **Cloud Coverage**: 25% weight  
- **Precipitation Probability**: 20% weight
- **Wind Speed**: 10% weight
- **Humidity Level**: 5% weight

### Score Classification
- **Excellent (80-100)**: Perfect drying conditions
- **Good (60-79)**: Good drying conditions
- **Fair (40-59)**: Acceptable but not ideal
- **Poor (20-39)**: Not recommended
- **Bad (0-19)**: Avoid outdoor drying

## Environment Variables

### Backend (.env)
```bash
# Required
OPENWEATHER_API_KEY=your_api_key
JWT_SECRET=your_jwt_secret

# Optional (with defaults)
PORT=8080
HOST=localhost
DATABASE_PATH=./data/weather_drying_app.db
CACHE_DURATION_MINUTES=30
RATE_LIMIT_REQUESTS=100
```

### Frontend (lynx.config.js)
```javascript
module.exports = {
  entry: './src/main.js',
  target: 'android',
  output: {
    path: './dist/android',
    bundleName: 'WeatherDryingApp'
  },
  define: {
    API_BASE_URL: process.env.API_BASE_URL || 'http://localhost:8080/api'
  }
}
```

## Testing

### Backend Tests
```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific test file
go test ./services/weather

# Run benchmarks
go test -bench=. ./...
```

### Frontend Tests
```bash
# Run unit tests
npm test

# Run with coverage
npm run test:coverage

# Run E2E tests
npm run test:e2e
```

## Deployment

### Backend Production Deployment

```bash
# Build binary
go build -ldflags="-s -w" -o weather-drying-api main.go

# Create production directory
mkdir -p /opt/weather-drying-app
cp weather-drying-api /opt/weather-drying-app/
cp .env.production /opt/weather-drying-app/.env

# Create systemd service
sudo cp weather-drying.service /etc/systemd/system/
sudo systemctl enable weather-drying
sudo systemctl start weather-drying
```

### Frontend Production Build

```bash
# Build for production
npm run build:prod

# Generate APK
npm run build:android:prod

# Upload to Google Play Console
# Follow Google Play deployment guidelines
```

## Troubleshooting

### Common Issues

**Backend won't start**
- Check if port 8080 is available
- Verify OpenWeatherMap API key is valid
- Ensure database directory has write permissions

**API calls failing**
- Verify internet connection
- Check OpenWeatherMap API rate limits
- Ensure API key is correctly set in .env

**Android build fails**
- Ensure Android Studio is properly installed
- Check Android SDK paths
- Verify device/emulator is connected

**Location not working**
- Ensure location permissions are granted
- Check GPS is enabled on device
- Verify location services are available

### Logs and Debugging

**Backend logs**
```bash
# View logs
tail -f logs/weather-drying.log

# Debug mode
DEBUG=true go run main.go
```

**Frontend debugging**
```bash
# Development mode with debug console
npm run dev:debug

# Android logcat
adb logcat | grep WeatherDryingApp
```

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Support

- 📧 Email: support@weatherdryingapp.com
- 🐛 Issues: [GitHub Issues](https://github.com/your-repo/issues)
- 📖 Documentation: [Wiki](https://github.com/your-repo/wiki)

## Acknowledgments

- [OpenWeatherMap](https://openweathermap.org/) for weather data API
- [Lynx.js](https://lynx.js.org/) for native mobile development framework
- [Gin](https://gin-gonic.com/) for Go web framework