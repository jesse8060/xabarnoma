package main

import (
	"log"
	"net/http"

	"xabarnoma/internal/config"
	"xabarnoma/internal/database"
	"xabarnoma/internal/redis"
	"xabarnoma/internal/websocket"
)

func main() {
	cfg := config.Load()

	db, err := database.NewPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	rdb := redis.New(cfg.RedisURL)
	defer rdb.Close()

	hub := websocket.NewHub()

	go hub.Run()

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		websocket.HandleConnection(hub, w, r)
	})

	log.Printf("server running on :%s", cfg.Port)

	err = http.ListenAndServe(":"+cfg.Port, nil)
	if err != nil {
		log.Fatal(err)
	}
}
