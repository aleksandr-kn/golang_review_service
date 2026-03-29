package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port         string
	RedisAddr    string
	WorkersCount int
	DBPath       string
}

func Load() *Config {
	workersStr := getEnv("WORKERS_COUNT", "3")
	workers, err := strconv.Atoi(workersStr)
	if err != nil {
		workers = 3
	}

	return &Config{
		Port:         getEnv("PORT", "8080"),
		RedisAddr:    getEnv("REDIS_ADDR", "localhost:6379"),
		WorkersCount: workers,
		DBPath:       getEnv("DB_PATH", "./reviews.db"),
	}
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
