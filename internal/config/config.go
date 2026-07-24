package config

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DatabaseURL string
	RedisURL    string
	JWTSecret   string

	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	WSReadBufferSize  int
	WSWriteBufferSize int
}

func Load() Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found")
	}
	return Config{
		Port:        getEnv("PORT"),
		DatabaseURL: getEnv("DATABASE_URL"),
		RedisURL:    getEnv("REDIS_URL"),
		JWTSecret:   getEnv("JWT_SECRET"),

		ReadTimeout:       getDuration("SERVER_READ_TIMEOUT"),
		WriteTimeout:      getDuration("SERVER_WRITE_TIMEOUT"),
		IdleTimeout:       getDuration("SERVER_IDLE_TIMEOUT"),
		WSReadBufferSize:  getInt("WS_READ_BUFFER_SIZE"),
		WSWriteBufferSize: getInt("WS_WRITE_BUFFER_SIZE"),
	}
}

func getEnv(key string) string {
	value := os.Getenv(key)
	return value
}

func getDuration(key string) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return 0
	}
	d, err := time.ParseDuration(value)
	if err != nil {
		log.Fatalf("invalid duration for %s: %v", key, err)
	}
	return d
}

func getInt(key string) int {
	value := os.Getenv(key)
	if value == "" {
		return 0
	}
	i, err := strconv.Atoi(value)
	if err != nil {
		log.Fatalf("invalid integer for %s: %v", key, err)
	}
	return i
}
