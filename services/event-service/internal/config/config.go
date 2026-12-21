package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port  string
	DBDSN string
}

func Load() (Config, error) {
	_ = godotenv.Load()

	port := os.Getenv("EVENT_SERVICE_PORT")
	if port == "" {
		port = "8081"
	}

	dsn := os.Getenv("EVENT_DB_DSN")
	if dsn == "" {
		return Config{}, fmt.Errorf("in env dsn is empty")
	}

	return Config{Port: port, DBDSN: dsn}, nil
}
