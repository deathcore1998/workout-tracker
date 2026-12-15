package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/deathcore1998/workout-tracker/internal/config"
	"github.com/deathcore1998/workout-tracker/internal/database"
	"github.com/deathcore1998/workout-tracker/internal/handlers"
	"github.com/deathcore1998/workout-tracker/internal/logger"
	"github.com/deathcore1998/workout-tracker/internal/middleware"
	"github.com/deathcore1998/workout-tracker/internal/repositories"
	"github.com/deathcore1998/workout-tracker/internal/services"

	_ "github.com/deathcore1998/workout-tracker/docs"

	httpSwagger "github.com/swaggo/http-swagger"
)

// @securityDefinitions.apikey 	BearerAuth
// @in 							header
// @name 						Authorization
// @description 				Type "Bearer" followed by a space and JWT token.
// @title           			Workout Tracker API
// @version         			1.0
// @description     			REST API for tracking workouts
// @host            			localhost:8080
// @BasePath        			/
func main() {

	env := os.Getenv("ENV")
	if env == "" {
		env = "development"
	}

	logger.Setup(env)
	slog.Info("starting workout-tracker API", "env", env)

	ctx := context.Background()
	cfg := config.Load()
	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	defer pool.Close()

	refreshTokenRepo := repositories.NewRefreshTokenRepository(pool)
	refreshTokenService := services.NewRefreshTokenService(refreshTokenRepo, 30*24*time.Hour)

	userRepo := repositories.NewUserRepository(pool)
	userService := services.NewUserService(userRepo, refreshTokenService, cfg.JWTSecret)
	userHandler := handlers.NewUserHandler(userService)

	workoutRepo := repositories.NewWorkoutRepository(pool)
	workoutService := services.NewWorkoutService(workoutRepo)
	workoutHandler := handlers.NewWorkoutHandler(workoutService)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /register", userHandler.Register)
	mux.HandleFunc("POST /login", userHandler.Login)

	mux.HandleFunc("POST /refresh", userHandler.Refresh)
	mux.HandleFunc("POST /logout", userHandler.Logout)

	authMiddleware := middleware.Auth(cfg.JWTSecret)
	mux.Handle("GET /profile", authMiddleware(http.HandlerFunc(userHandler.GetProfile)))

	mux.Handle("POST /workouts", authMiddleware(http.HandlerFunc(workoutHandler.Create)))
	mux.Handle("GET /workouts", authMiddleware(http.HandlerFunc(workoutHandler.List)))
	mux.Handle("GET /workouts/{id}", authMiddleware(http.HandlerFunc(workoutHandler.Get)))
	mux.Handle("PUT /workouts/{id}", authMiddleware(http.HandlerFunc(workoutHandler.Update)))
	mux.Handle("DELETE /workouts/{id}", authMiddleware(http.HandlerFunc(workoutHandler.Delete)))

	fmt.Printf("Server running on http://localhost: %s\n", cfg.ServerPort)

	// Swagger UI
	mux.Handle("/swagger/", httpSwagger.WrapHandler)

	loggedMux := middleware.Logger(mux)
	if err := http.ListenAndServe(":"+cfg.ServerPort, loggedMux); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
