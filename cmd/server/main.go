package main

import (
	"net/http"
	"pingo/internal/logger"
	"pingo/internal/middleware"

	"pingo/internal/config"
	"pingo/internal/database"
	"pingo/internal/redis"
	"pingo/internal/websocket"

	docs "pingo/docs"

	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Pingo API
// @version 1.0
// @description Pingo backend service
// @BasePath /api/v1
func main() {
	log := logger.New()
	cfg := config.Load()

	db, err := database.NewPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to postgres")
	}
	defer db.Close()

	rdb := redis.New(cfg.RedisURL)
	defer rdb.Close()

	hub := websocket.NewHub()

	go hub.Run()

	docs.SwaggerInfo.BasePath = "/api/v1"
	mux := http.NewServeMux()

	mux.Handle("/swagger/", httpSwagger.WrapHandler)
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		websocket.HandleConnection(hub, w, r)
	})

	handler := middleware.RequestLogger(log)(mux)

	log.Info().Str("port", cfg.Port).Msg("server running")

	if err := http.ListenAndServe(":"+cfg.Port, handler); err != nil {
		log.Fatal().Err(err).Msg("server stopped")
	}
}
