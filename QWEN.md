# Weather Clothes Drying Forecast App - Development Plan

## Project Overview
A weather forecast mobile application specifically designed to help users identify optimal days for drying clothes outdoors. The app will analyze weather data to determine which days are best for outdoor drying based on sunshine, cloud coverage, and other relevant weather factors.

## Technology Stack
- **Backend**: Go (Golang) REST API
- **Frontend**: Lynx.js (JavaScript framework for native Android apps)
- **Weather API**: OpenWeatherMap API (free tier)
- **Database**: SQLite for simplicity (user data and caching)
- **Mobile Platform**: Android

## Core Features

### 1. Weather Data Processing
- Fetch current and forecast weather data from OpenWeatherMap API
- Process data for:
  - Sunshine hours/intensity
  - Cloud coverage percentage
  - Precipitation probability
  - Wind speed (helps drying)
  - Humidity levels
  - Temperature ranges

### 2. Clothes Drying Optimization Algorithm
- **Sunny Day Score** (0-100):
  - Sunshine hours: 40% weight
  - Cloud coverage: 25% weight
  - Precipitation: 20% weight
  - Wind speed: 10% weight
  - Humidity: 5% weight

- **Day Classification**:
  - Excellent (80-100): Perfect drying conditions
  - Good (60-79): Good drying conditions
  - Fair (40-59): Acceptable but not ideal
  - Poor (20-39): Not recommended
  - Bad (0-19): Avoid outdoor drying

### 3. Mobile User Interface (Lynx.js Android App)
- **Main Dashboard**:
  - Current weather summary with cards
  - Today's drying recommendation with visual indicators
  - 7-day forecast carousel
  - Quick glance color-coded badges

- **Detailed Forecast View**:
  - Hourly breakdown for next 48 hours
  - Interactive weather charts
  - Drying score explanation with tooltips
  - Best time windows for drying

- **Location Management**:
  - GPS auto-detection
  - Manual location search
  - Multiple saved locations
  - Location-based notifications

- **Settings & Preferences**:
  - User profile and preferences
  - Notification settings
  - Drying tolerance adjustments
  - App theme and display options

- **Native Android Features**:
  - Push notifications for optimal drying days
  - Home screen widgets
  - System integration (share, calendar)
  - Offline mode with cached data

## API Integration

### Backend REST API (Go)
- **Weather Endpoints**:
  - `GET /api/weather/current/:location`
  - `GET /api/weather/forecast/:location`
  - `GET /api/weather/hourly/:location`

- **Drying Score Endpoints**:
  - `GET /api/drying/score/:location`
  - `GET /api/drying/recommendations/:location`
  - `GET /api/drying/best-times/:location`

- **User Management**:
  - `POST /api/auth/register`
  - `POST /api/auth/login`
  - `GET /api/user/preferences`
  - `PUT /api/user/preferences`

### OpenWeatherMap API Integration
- **Current Weather**: `/weather`
- **5 Day Forecast**: `/forecast`
- **One Call API**: `/onecall` (for detailed hourly data)

### Data Processing Pipeline
1. Backend fetches weather data from OpenWeatherMap API
2. Parse and validate response
3. Calculate drying scores using algorithm
4. Cache results in SQLite with expiration timestamps
5. Store user preferences in SQLite
6. Serve processed data via REST API to Lynx.js frontend

## Project Structure

```
cuacacuci/
├── backend/
│   ├── main.go
│   ├── api/
│   │   ├── handlers/
│   │   │   ├── weather.go
│   │   │   ├── drying.go
│   │   │   └── auth.go
│   │   ├── middleware/
│   │   │   └── auth.go
│   │   └── models.go
│   ├── services/
│   │   ├── weather.go
│   │   ├── dryer.go
│   │   └── calculator.go
│   ├── database/
│   │   ├── sqlite.go
│   │   └── migrations.go
│   └── config/
│       └── settings.go
├── frontend/
│   ├── package.json
│   ├── lynx.config.js
│   ├── src/
│   │   ├── main.js
│   │   ├── screens/
│   │   │   ├── Dashboard.js
│   │   │   ├── Forecast.js
│   │   │   ├── Settings.js
│   │   │   └── Locations.js
│   │   ├── components/
│   │   │   ├── WeatherCard.js
│   │   │   ├── DryingScore.js
│   │   │   └── Charts.js
│   │   ├── services/
│   │   │   └── api.js
│   │   └── utils/
│   │       └── helpers.js
│   └── android/
│       └── app/
├── shared/
│   └── types.go
├── scripts/
│   └── setup.sh
└── README.md
```

## Development Phases

### Phase 1: Backend API Development (Week 1-2)
- Set up Go project structure with REST API
- Implement OpenWeatherMap API client
- Create weather data models and SQLite database schema
- Build drying score calculation algorithm
- Set up SQLite database with migrations
- Create authentication and user management
- API testing and documentation

### Phase 2: Lynx.js Frontend Setup (Week 2-3)
- Set up Lynx.js project for Android development
- Configure Android build environment
- Create basic app navigation and screens
- Implement API client service
- Set up state management and data flow
- Basic UI components and styling

### Phase 3: Core Features Implementation (Week 3-4)
- Build main dashboard with weather cards
- Implement drying score visualization
- Create 7-day forecast carousel
- Add location management with GPS
- Implement detailed forecast view with charts
- Add user preferences and settings

### Phase 4: Native Android Integration (Week 4-5)
- Implement push notifications
- Create home screen widgets
- Add offline mode with local caching
- System integration (share, calendar events)
- Performance optimization
- Error handling and edge cases

### Phase 5: Testing & Polish (Week 5-6)
- Unit and integration testing
- UI/UX testing and improvements
- Security audit and hardening
- Performance profiling
- Beta testing and feedback
- Final bug fixes and optimization

## Configuration Requirements

### Backend Environment Variables
```bash
# Server Configuration
PORT=8080
HOST=localhost

# Database Configuration
DATABASE_URL=./weather_drying_app.db
DATABASE_PATH=./data/weather_drying_app.db

# External APIs
OPENWEATHER_API_KEY=your_api_key_here
OPENWEATHER_BASE_URL=https://api.openweathermap.org/data/2.5

# JWT Configuration
JWT_SECRET=your_jwt_secret_here
JWT_EXPIRY_HOURS=24

# App Configuration
CACHE_DURATION_MINUTES=30
RATE_LIMIT_REQUESTS=100
RATE_LIMIT_WINDOW_MINUTES=15
```

### Frontend Configuration (lynx.config.js)
```javascript
module.exports = {
  entry: './src/main.js',
  target: 'android',
  output: {
    path: './dist/android',
    bundleName: 'WeatherDryingApp'
  },
  plugins: [
    '@lynxjs/plugin-android',
    '@lynxjs/plugin-navigation'
  ],
  define: {
    API_BASE_URL: process.env.API_BASE_URL || 'http://localhost:8080/api'
  }
}
```

### User Preferences (stored in backend)
```json
{
  "userId": "user123",
  "preferences": {
    "units": "metric", // metric or imperial
    "temperatureRange": {
      "min": 15,
      "max": 30
    },
    "windTolerance": "medium", // low, medium, high
    "cloudThreshold": 30, // percentage
    "notifications": {
      "optimalDays": true,
      "weatherChanges": true,
      "morningForecast": true
    },
    "locations": [
      {
        "name": "Home",
        "lat": 40.7128,
        "lon": -74.0060,
        "isDefault": true
      }
    ]
  }
}
```

## Error Handling & Resilience

### Backend Error Handling
- API rate limiting with exponential backoff
- Network connectivity issues with retry logic
- Invalid API responses with validation
- SQLite database connection management
- Graceful degradation with cached data
- Comprehensive logging and monitoring

### Frontend Error Handling
- Network request failures with offline mode
- API response validation and error states
- Location service permission handling
- Push notification permission management
- App crash reporting and recovery
- User-friendly error messages

### System Resilience
- SQLite cache fallback when API is unavailable
- Local storage for critical user data
- Background sync when connectivity restored
- Circuit breaker pattern for external APIs
- Health checks and monitoring endpoints

## Dependencies

### Backend Dependencies
```go
// go.mod
module cuacacuci

go 1.21

require (
    github.com/gin-gonic/gin v1.9.1
    github.com/mattn/go-sqlite3 v1.14.17
    github.com/golang-jwt/jwt/v5 v5.0.0
    github.com/joho/godotenv v1.4.0
    gopkg.in/go-playground/validator.v9 v9.31.0
)
```

### Frontend Dependencies
```json
{
  "name": "weather-drying-frontend",
  "version": "1.0.0",
  "dependencies": {
    "@lynxjs/core": "^1.0.0",
    "@lynxjs/navigation": "^1.0.0",
    "@lynxjs/android": "^1.0.0",
    "axios": "^1.5.0",
    "chart.js": "^4.4.0",
    "date-fns": "^2.30.0"
  },
  "devDependencies": {
    "@lynxjs/cli": "^1.0.0",
    "babel-core": "^6.26.3",
    "webpack": "^5.88.0"
  }
}
```

## Installation & Setup

### Prerequisites
- Go 1.21+
- Node.js 18+
- Android Studio
- SQLite 3+

### Backend Setup
```bash
# Clone repository
git clone <repo-url>
cd cuacacuci/backend

# Install dependencies
go mod download

# Set up environment variables
cp .env.example .env
# Edit .env with your configuration

# Create data directory and initialize database
mkdir -p data
go run main.go --migrate

# Run server
go run main.go
```

### Frontend Setup
```bash
# Navigate to frontend
cd ../frontend

# Install dependencies
npm install

# Configure Android development
npx lynx setup android

# Run development server
npm run dev

# Build for Android
npm run build:android
```

## Success Metrics
- Accurate drying recommendations (>85% user satisfaction)
- Fast API response times (<500ms p95)
- Reliable mobile app performance (>99% crash-free)
- High user engagement (daily active users)
- Low battery consumption on mobile devices
- Effective push notification CTR (>15%)
