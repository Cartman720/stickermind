package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv   string
	AppPort  string
	GinMode  string
	MongoURI string
	MongoDB  string
}

func Load() (*Config, error) {
	_ = godotenv.Load()
	return &Config{
		AppEnv:   env("APP_ENV", "development"),
		AppPort:  env("APP_PORT", "4000"),
		GinMode:  env("GIN_MODE", "debug"),
		MongoURI: env("MONGO_URI", "mongodb://root:root@localhost:27017"),
		MongoDB:  env("MONGO_DB", "stickermind"),
	}, nil
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
