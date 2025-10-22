package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"cloud.google.com/go/firestore"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/api/option"

	"github.com/bididudobackend/server/internal/config"
	"github.com/bididudobackend/server/internal/firebase"
	"github.com/bididudobackend/server/internal/handler"
	"github.com/bididudobackend/server/internal/logging"
	"github.com/bididudobackend/server/internal/metrics"
	"github.com/bididudobackend/server/internal/middleware"
	"github.com/bididudobackend/server/internal/repository"
	"github.com/bididudobackend/server/internal/service"
)

func main() {
	ctx := context.Background()
	cfg := config.MustLoad(ctx)

	options := []option.ClientOption{}
	if cfg.CredentialsFile != "" {
		options = append(options, option.WithCredentialsFile(cfg.CredentialsFile))
	}

	firestoreClient, err := firestore.NewClient(ctx, cfg.ProjectID, options...)
	if err != nil {
		log.Fatalf("failed to create firestore client: %v", err)
	}
	defer firestoreClient.Close()

	firebaseApp, err := firebase.Initialize(ctx, cfg.ProjectID, cfg.CredentialsFile)
	if err != nil {
		log.Fatalf("failed to initialize firebase app: %v", err)
	}

	logger := logging.New()
	metricsRecorder := metrics.New(cfg.MetricsNamespace, cfg.MetricsSubsystem)

	calendarRepo := repository.NewCalendarRepository(firestoreClient)
	presenceRepo := repository.NewPresenceRepository(firestoreClient)

	calendarService := service.NewCalendarService(calendarRepo, metricsRecorder, logger)
	presenceService := service.NewPresenceService(presenceRepo, calendarRepo, metricsRecorder, logger)

	authMiddleware := middleware.NewAuthMiddleware(firebaseApp.Auth)
	rateLimiter := middleware.NewRateLimiter(cfg.RateLimitPerMin, cfg.RateLimitBurst)
	metricsMiddleware := middleware.NewMetricsMiddleware(metricsRecorder)

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(metricsMiddleware.Handler())
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	api := router.Group("/api/v1")
	{
		api.Use(authMiddleware.Handle())
		api.Use(rateLimiter.Middleware())
		apiUsers := api.Group("/users/:uid")
		apiUsers.Use(middleware.RequireMatchingUID())

		calendarHandler := handler.NewCalendarHandler(calendarService)
		calendarHandler.RegisterRoutes(apiUsers)

		presenceHandler := handler.NewPresenceHandler(presenceService)
		presenceHandler.RegisterRoutes(apiUsers)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("server starting on port %s", cfg.Port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}
