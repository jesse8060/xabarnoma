package main

import (
	"pingo/internal/logger"
	"pingo/internal/middleware"

	"pingo/internal/user"
	appws "pingo/internal/websocket"

	fiberws "github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"

	_ "pingo/docs"

	"pingo/internal/config"
	"pingo/internal/database"
	"pingo/internal/redis"
)

// @title pingo API
// @version 1.0
// @description WebSocket-based messaging server, backed by PostgreSQL and Redis.
// @BasePath /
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

	hub := appws.NewHub()

	go hub.Run()

	app := fiber.New(fiber.Config{
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	})

	app.Use(middleware.RequestLogger(log))

	app.Get("/swagger/*", swagger.HandlerDefault)

	userRepo := user.NewUserRepository(db)
	userHandler := user.NewHandler(userRepo)
	app.Post("/api/register", userHandler.Register)

	app.Use("/ws", func(c *fiber.Ctx) error {
		if fiberws.IsWebSocketUpgrade(c) {
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})
	app.Get("/ws", appws.HandleConnection(hub, cfg.WSReadBufferSize, cfg.WSWriteBufferSize))

	log.Info().Str("port", cfg.Port).Msg("server running")

	if err := app.Listen(":" + cfg.Port); err != nil {
		log.Fatal().Err(err).Msg("server stopped")
	}
}
