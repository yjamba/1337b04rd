package config

import (
	"flag"
	"fmt"
	"os"
)

type Config struct {
	Port        int
	DatabaseURL string
	Help        bool
}

func Load() *Config {
	port := flag.Int("port", 8080, "Port number")
	help := flag.Bool("help", false, "Show help")
	flag.Parse()

	if *help {
		fmt.Println("usage: ...")
		os.Exit(0)
	}

	return &Config{
		Port:        *port,
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}
}
