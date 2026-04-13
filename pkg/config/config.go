package config

import (
	"os"
	"sync"

	db "github.com/adarsh-jaiss/zomato/internal/database"
	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv                string
	Port                  string
	JWTAccessTokenSecret  string
	DBConfig              db.Config
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		value = fallback
	}

	return value
}

var (
	instance *Config
	once     sync.Once
)

// Get returns the global config instance, initializing it if necessary
func Get() *Config {
	once.Do(
		func() {
			instance = load()
		})
	return instance
}

func load() *Config {
	// for loading enviroment (ENV=development go run .)
	env := os.Getenv("ENV")
	if env == "" {
		env = "development"
	}

	// err := godotenv.Load(".env." + env)
	// if err != nil {
	// 	// TODO : Add logging
	// 	panic(err)
	// }
	_ = godotenv.Load()
	return &Config{
		AppEnv:                getEnv("APP_ENV", env),
		Port:                  getEnv("PORT", "8080"),
		JWTAccessTokenSecret:  getEnv("JWT_ACCESS_TOKEN_SECRET", ""),
		DBConfig: db.Config{
			Host:     getEnv("POSTGRES_HOST", ""),
			Port:     getEnv("POSTGRES_PORT", ""),
			DBName:   getEnv("POSTGRES_DB", ""),
			Password: getEnv("POSTGRES_PASSWORD", ""),
			User:     getEnv("POSTGRES_USER", ""),
			SSLMode:  getEnv("DB_SSL_MODE", ""),
		},
	}
}
