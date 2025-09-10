package config

import (
	"flag"
	"fmt"
	"os"
)

type Config struct {
	Port        int
	DatabaseURL string
	S3Endpoint  string
	S3AccessKey string
	S3SecretKey string
	Help        bool
}

func Load() *Config {
	cfg := &Config{}

	// Флаги
	flag.IntVar(&cfg.Port, "port", getEnvInt("PORT", 8080), "Server port")
	flag.StringVar(&cfg.DatabaseURL, "db", getEnv("DATABASE_URL", "postgres://user:password@localhost:5432/mydb?sslmode=disable"), "Database URL")
	flag.StringVar(&cfg.S3Endpoint, "s3-endpoint", getEnv("S3_ENDPOINT", "localhost:9000"), "MinIO endpoint")
	flag.StringVar(&cfg.S3AccessKey, "s3-access-key", getEnv("S3_ACCESS_KEY", "minioadmin"), "MinIO access key")
	flag.StringVar(&cfg.S3SecretKey, "s3-secret-key", getEnv("S3_SECRET_KEY", "minioadmin"), "MinIO secret key")
	flag.BoolVar(&cfg.Help, "help", false, "Show help")

	flag.Parse()

	if cfg.Help {
		fmt.Println("Usage: 1337b04rd [--port N] [--db DATABASE_URL] [--s3-endpoint ENDPOINT] [--s3-access-key KEY] [--s3-secret-key SECRET]")
		os.Exit(0)
	}

	return cfg
}

// Получение строки из env с дефолтом
func getEnv(key, def string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return def
}

// Получение int из env с дефолтом
func getEnvInt(key string, def int) int {
	if val, ok := os.LookupEnv(key); ok {
		var i int
		_, err := fmt.Sscanf(val, "%d", &i)
		if err == nil {
			return i
		}
	}
	return def
}
