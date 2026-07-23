package main

import (
	"net/http"
	"xabarnoma/internal/logger"
	"xabarnoma/internal/middleware"

	"xabarnoma/internal/config"
	"xabarnoma/internal/database"
	"xabarnoma/internal/redis"
	"xabarnoma/internal/websocket"
)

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

	mux := http.NewServeMux()

	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		websocket.HandleConnection(hub, w, r)
	})

	handler := middleware.RequestLogger(log)(mux)

	log.Info().Str("port", cfg.Port).Msg("server running")

	if err := http.ListenAndServe(":"+cfg.Port, handler); err != nil {
		log.Fatal().Err(err).Msg("server stopped")
	}
}
