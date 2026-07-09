package main

import (
	"fmt"
	"os"

	"employee-portal/internal/config"
	"employee-portal/internal/db"
	"employee-portal/internal/handlers"
	"employee-portal/internal/middleware"
	"employee-portal/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	cfg := config.Load()

	database, err := db.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}

	if err := db.AutoMigrate(database); err != nil {
		log.Fatal().Err(err).Msg("auto-migrate failed")
	}

	r := gin.Default()

	// Public routes
	authHandler := handlers.NewAuthHandler(database)
	r.POST("/auth/login", authHandler.Login)

	// Protected routes (JWT required)
	protected := r.Group("/", middleware.JWTAuth())

	profileHandler := handlers.NewProfileHandler(database)
	protected.GET("/profile", profileHandler.GetProfile)
	protected.PUT("/profile", profileHandler.UpdateProfile)

	// Manager/HR routes
	leaveHandler := handlers.NewLeaveHandler(database)
	managerRoutes := protected.Group("/manager", middleware.RequireRole(models.RoleManager, models.RoleHR))
	managerRoutes.GET("/leave-requests", leaveHandler.GetManagerLeaveRequests)
	managerRoutes.PATCH("/leave-requests/:id/approve", leaveHandler.ApproveLeaveRequest)
	managerRoutes.PATCH("/leave-requests/:id/reject", leaveHandler.RejectLeaveRequest)

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Info().Str("addr", addr).Msg("starting server")
	if err := r.Run(addr); err != nil {
		log.Fatal().Err(err).Msg("server exited")
	}
}
