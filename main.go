package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"spotsync/handler"
	"spotsync/models"
	"spotsync/repository"
	"spotsync/service"

	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// CustomValidator integrates go-playground/validator with Echo
type CustomValidator struct {
	validator *validator.Validate
}

func (cv *CustomValidator) Validate(i any) error {
	if err := cv.validator.Struct(i); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return nil
}

func main() {
	// 1. Load Environment Variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on system environment variables")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dsn := os.Getenv("DATABASE_URL")
	
	// 2. Database Connection & Migration
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		TranslateError: true, // Translates DB errors to GORM errors (e.g., ErrDuplicatedKey)
	})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	} else {
		fmt.Println("Database connection successful")
	}

	// Configure connection pooling
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("Failed to configure database connection pool:", err)
	} else {
		sqlDB.SetMaxIdleConns(10)
		sqlDB.SetMaxOpenConns(100)
		sqlDB.SetConnMaxLifetime(time.Hour)
	}

	// Auto-migrate models
	db.AutoMigrate(&models.User{}, &models.ParkingZone{}, &models.Reservation{})

	// 3. Setup Echo Server
	e := echo.New()
	
	// Standard tutorial preferences for Echo
	e.Validator = &CustomValidator{validator: validator.New()}
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Plug in the Centralized Error Handler
	e.HTTPErrorHandler = handler.CustomHTTPErrorHandler
	
	e.GET("/", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"success": true,
			"message": "Welcome to SpotSync API. Server is running successfully!",
			"data":    nil,
		})
	})

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"success": true,
			"message": "SpotSync API is running",
			"data":    nil,
		})
	})

	// 4. Dependency Injection Setup

	// Auth Module
	jwtSecret := os.Getenv("JWT_SECRET")
	jwtSvc := service.NewJWTService(jwtSecret)

	userRepo := repository.NewUserRepository(db)
	authSvc := service.NewAuthService(userRepo, jwtSvc)
	authHandler := handler.NewAuthHandler(authSvc)

	// Parking Zones Module
	zoneRepo := repository.NewZoneRepository(db)
	zoneSvc := service.NewZoneService(zoneRepo)
	zoneHandler := handler.NewZoneHandler(zoneSvc)

	// Reservations Module
	reservationRepo := repository.NewReservationRepository(db)
	reservationSvc := service.NewReservationService(reservationRepo)
	reservationHandler := handler.NewReservationHandler(reservationSvc)

	// Register Routes
	handler.RegisterAuthRoutes(e, authHandler)
	handler.RegisterZoneRoutes(e, zoneHandler, jwtSvc)
	handler.RegisterReservationRoutes(e, reservationHandler, jwtSvc)

	// 5. Start Server
	if err := e.Start(fmt.Sprintf(":%s", port)); err != nil {
		e.Logger.Fatal("Failed to start server", err)
	}
}
