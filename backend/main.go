package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"

	"weather-drying-app/api/handlers"
	"weather-drying-app/api/middleware"
	"weather-drying-app/config"
	"weather-drying-app/database"
	"weather-drying-app/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// Parse command line flags
	migrate := flag.Bool("migrate", false, "Run database migrations")
	flag.Parse()

	// Load configuration
	cfg := config.LoadConfig()

	// Initialize database
	db, err := database.NewDB(cfg.Database.Path)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Run migrations if requested
	if *migrate {
		log.Println("Running database migrations...")
		if err := db.Migrate(); err != nil {
			log.Fatalf("Failed to run migrations: %v", err)
		}
		log.Println("Migrations completed successfully")
		return
	}

	// Initialize repositories
	userRepo := database.NewUserRepository(db)
	prefsRepo := database.NewPreferencesRepository(db)
	cacheRepo := database.NewCacheRepository(db)

	// Initialize services
	authService := services.NewAuthService(userRepo, cfg.JWT)
	weatherService := services.NewWeatherService(cfg.API.OpenWeatherMap, cacheRepo)
	dryingService := services.NewDryingService(weatherService)
	userService := services.NewUserService(userRepo, prefsRepo)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	weatherHandler := handlers.NewWeatherHandler(weatherService)
	dryingHandler := handlers.NewDryingHandler(dryingService)
	userHandler := handlers.NewUserHandler(userService)

	// Set Gin mode
	if cfg.App.CacheDurationMinutes > 0 {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	// Create router
	router := gin.Default()

	// Add middleware
	router.Use(middleware.CORS())
	router.Use(middleware.Logger())
	router.Use(middleware.Recovery())
	router.Use(middleware.RateLimit(cfg.App.RateLimitRequests, cfg.App.RateLimitWindowMinutes))

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"message": "Weather Drying API is running",
		})
	})

	// API routes
	api := router.Group("/api")
	{
		// Authentication routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Protected routes
		protected := api.Group("/")
		protected.Use(middleware.AuthRequired(cfg.JWT.Secret))
		{
			// Weather routes
			weather := protected.Group("/weather")
			{
				weather.GET("/current/:location", weatherHandler.GetCurrentWeather)
				weather.GET("/forecast/:location", weatherHandler.GetForecast)
				weather.GET("/hourly/:location", weatherHandler.GetHourlyForecast)
			}

			// Drying score routes
			drying := protected.Group("/drying")
			{
				drying.GET("/score/:location", dryingHandler.GetDryingScore)
				drying.GET("/recommendations/:location", dryingHandler.GetRecommendations)
				drying.GET("/best-times/:location", dryingHandler.GetBestTimes)
			}

			// User routes
			user := protected.Group("/user")
			{
				user.GET("/preferences", userHandler.GetPreferences)
				user.PUT("/preferences", userHandler.UpdatePreferences)
				user.GET("/profile", userHandler.GetProfile)
			}
		}
	}

	// Start server
	addr := fmt.Sprintf("%s:%s", cfg.Host, cfg.Port)
	log.Printf("Starting server on %s", addr)
	
	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}