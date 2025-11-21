# Weather Clothes Drying Forecast App - Development Plan

## Project Overview
A weather forecast mobile application specifically designed to help users identify optimal days for drying clothes outdoors. The app will analyze weather data to determine which days are best for outdoor drying based on sunshine, cloud coverage, and other relevant weather factors.

## Technology Stack
- **Backend**: Go (Golang) REST API
- **Frontend**: Kotlin with Jetpack Compose (native Android)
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

### 3. Mobile User Interface (Kotlin Jetpack Compose Android App)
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
6. Serve processed data via REST API to Kotlin Jetpack Compose frontend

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
├── android/
│   ├── app/
│   │   ├── build.gradle.kts
│   │   ├── src/
│   │   │   ├── main/
│   │   │   │   ├── java/com/cuacacuci/
│   │   │   │   │   ├── MainActivity.kt
│   │   │   │   │   ├── ui/
│   │   │   │   │   │   ├── theme/
│   │   │   │   │   │   │   ├── Color.kt
│   │   │   │   │   │   │   ├── Theme.kt
│   │   │   │   │   │   │   └── Type.kt
│   │   │   │   │   │   ├── screens/
│   │   │   │   │   │   │   ├── DashboardScreen.kt
│   │   │   │   │   │   │   ├── ForecastScreen.kt
│   │   │   │   │   │   │   ├── SettingsScreen.kt
│   │   │   │   │   │   │   └── LocationsScreen.kt
│   │   │   │   │   │   ├── components/
│   │   │   │   │   │   │   ├── WeatherCard.kt
│   │   │   │   │   │   │   ├── DryingScore.kt
│   │   │   │   │   │   │   └── Charts.kt
│   │   │   │   │   │   └── navigation/
│   │   │   │   │   │       └── AppNavigation.kt
│   │   │   │   │   ├── data/
│   │   │   │   │   │   ├── api/
│   │   │   │   │   │   │   └── WeatherApiService.kt
│   │   │   │   │   │   ├── models/
│   │   │   │   │   │   │   └── WeatherModels.kt
│   │   │   │   │   │   └── repository/
│   │   │   │   │   │       └── WeatherRepository.kt
│   │   │   │   │   └── utils/
│   │   │   │   │       └── Helpers.kt
│   │   │   │   └── AndroidManifest.xml
│   │   │   └── test/
│   │   └── build.gradle.kts
│   ├── build.gradle.kts
│   ├── gradle.properties
│   └── settings.gradle.kts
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

### Phase 2: Kotlin Jetpack Compose Android Setup (Week 2-3)
- Set up Android project with Kotlin and Jetpack Compose
- Configure Gradle build system and dependencies
- Create basic app navigation with Compose Navigation
- Implement Material Design 3 theming
- Set up Retrofit for API communication
- Create basic UI components and screens

### Phase 3: Core Features Implementation (Week 3-4)
- Build main dashboard with weather cards using Jetpack Compose
- Implement drying score visualization with custom Compose components
- Create 7-day forecast carousel with LazyRow and cards
- Add location management with GPS and LocationManager
- Implement detailed forecast view with MPAndroidChart
- Add user preferences and settings with DataStore

### Phase 4: Native Android Integration (Week 4-5)
- Implement push notifications with Firebase Cloud Messaging
- Create home screen widgets with Glance
- Add offline mode with Room database and caching
- System integration (share, calendar events)
- Performance optimization with Compose optimization
- Error handling and edge cases with proper exception handling

### Phase 5: Testing & Polish (Week 5-6)
- Unit and integration testing with JUnit and Espresso
- UI/UX testing and improvements with Compose testing
- Security audit and hardening
- Performance profiling with Android Profiler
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

### Android App Configuration (build.gradle.kts)
```kotlin
// App level build.gradle.kts
plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
    id("kotlin-kapt")
    id("dagger.hilt.android.plugin")
    id("kotlin-parcelize")
}

android {
    namespace = "com.cuacacuci"
    compileSdk = 34

    defaultConfig {
        applicationId = "com.cuacacuci"
        minSdk = 24
        targetSdk = 34
        versionCode = 1
        versionName = "1.0"

        testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"
        vectorDrawables {
            useSupportLibrary = true
        }
    }

    buildTypes {
        release {
            isMinifyEnabled = false
            proguardFiles(
                getDefaultProguardFile("proguard-android-optimize.txt"),
                "proguard-rules.pro"
            )
        }
        debug {
            buildConfigField("String", "API_BASE_URL", "\"http://10.0.2.2:8080/api/\"")
        }
    }
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_1_8
        targetCompatibility = JavaVersion.VERSION_1_8
    }
    kotlinOptions {
        jvmTarget = "1.8"
    }
    buildFeatures {
        compose = true
        buildConfig = true
    }
    composeOptions {
        kotlinCompilerExtensionVersion = "1.5.4"
    }
    packaging {
        resources {
            excludes += "/META-INF/{AL2.0,LGPL2.1}"
        }
    }
}

dependencies {
    // Core Android
    implementation("androidx.core:core-ktx:1.12.0")
    implementation("androidx.lifecycle:lifecycle-runtime-ktx:2.7.0")
    implementation("androidx.activity:activity-compose:1.8.2")

    // Compose BOM
    implementation(platform("androidx.compose:compose-bom:2023.10.01"))
    implementation("androidx.compose.ui:ui")
    implementation("androidx.compose.ui:ui-graphics")
    implementation("androidx.compose.ui:ui-tooling-preview")
    implementation("androidx.compose.material3:material3")

    // Navigation
    implementation("androidx.navigation:navigation-compose:2.7.5")

    // Network
    implementation("com.squareup.retrofit2:retrofit:2.9.0")
    implementation("com.squareup.retrofit2:converter-gson:2.9.0")
    implementation("com.squareup.okhttp3:logging-interceptor:4.12.0")

    // Dependency Injection
    implementation("com.google.dagger:hilt-android:2.48")
    implementation("androidx.hilt:hilt-navigation-compose:1.1.0")
    kapt("com.google.dagger:hilt-compiler:2.48")

    // Location
    implementation("com.google.android.gms:play-services-location:21.0.1")

    // Charts
    implementation("com.github.PhilJay:MPAndroidChart:v3.1.0")

    // Notifications
    implementation("com.google.firebase:firebase-messaging-ktx:23.4.0")

    // Widgets
    implementation("androidx.glance:glance-appwidget:1.0.0")

    // DataStore
    implementation("androidx.datastore:datastore-preferences:1.0.0")

    // Room
    implementation("androidx.room:room-runtime:2.6.1")
    implementation("androidx.room:room-ktx:2.6.1")
    kapt("androidx.room:room-compiler:2.6.1")

    // Testing
    testImplementation("junit:junit:4.13.2")
    androidTestImplementation("androidx.test.ext:junit:1.1.5")
    androidTestImplementation("androidx.test.espresso:espresso-core:3.5.1")
    androidTestImplementation(platform("androidx.compose:compose-bom:2023.10.01"))
    androidTestImplementation("androidx.compose.ui:ui-test-junit4")
    debugImplementation("androidx.compose.ui:ui-tooling")
    debugImplementation("androidx.compose.ui:ui-test-manifest")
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
```kotlin
// Android dependencies are defined in build.gradle.kts above
// Key dependencies include:
- Jetpack Compose for UI
- Retrofit for API calls
- Hilt for dependency injection
- Room for local database
- DataStore for preferences
- Navigation Compose for navigation
- MPAndroidChart for charts
- Play Services Location for GPS
- Firebase Cloud Messaging for notifications
- Glance for widgets
```

## Installation & Setup

### Prerequisites
- Go 1.21+
- Android Studio Hedgehog | 2023.1.1 or later
- Kotlin 1.9.10+
- Android SDK (API 24-34)
- SQLite 3+
- Git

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

### Android App Setup
```bash
# Navigate to android directory
cd android

# Open project in Android Studio
# The project will automatically sync Gradle and download dependencies

# Or build via command line
./gradlew assembleDebug

# Install on connected device/emulator
./gradlew installDebug

# Run tests
./gradlew test
```

## Success Metrics
- Accurate drying recommendations (>85% user satisfaction)
- Fast API response times (<500ms p95)
- Reliable mobile app performance (>99% crash-free)
- High user engagement (daily active users)
- Low battery consumption on mobile devices
- Effective push notification CTR (>15%)
