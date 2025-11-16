package config

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

type Config struct {
	DBDSN string // data source name
}

func Load() *Config {
	envFile := filepath.Join("..", ".env")
	if err := godotenv.Load(envFile); err != nil {
		log.Println("No .env file found, using system env vars")
	}
	myName := os.Getenv("MY_NAME")
	fmt.Println(myName)
	dataSourceName := os.Getenv("DB_DSN")
	return &Config{
		DBDSN: dataSourceName,
	}
}
