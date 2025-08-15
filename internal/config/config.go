package config

import (
	"fmt"
	"log"
	"net/url"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
    HTTPPort string
    Env      string
    APIKey   string

    DBHost     string
    DBPort     string
    DBUser     string
    DBPassword string
    DBName     string
}

func Load() *Config {
    _ = godotenv.Load() 

    cfg := &Config{
        HTTPPort:   getEnv("HTTP_PORT", "8080"),
        Env:        getEnv("ENV", "development"),
        APIKey:     getEnv("API_KEY", ""),
        DBHost:     getEnv("DB_HOST", ""),
        DBPort:     getEnv("DB_PORT", ""),
        DBUser:     getEnv("DB_USER", ""),
        DBPassword: getEnv("DB_PASSWORD", ""),
        DBName:     getEnv("DB_NAME", ""),
    }

    if cfg.APIKey == "" {
        log.Fatal("API_KEY is required")
    }
    
    if cfg.DBHost == "" || cfg.DBPort == "" || cfg.DBUser == "" || cfg.DBName == "" {
        log.Fatal("DB_HOST, DB_PORT, DB_USER, DB_NAME are required")
    }
    return cfg
}


func (c *Config) DSN() string {
    
    user := url.UserPassword(c.DBUser, c.DBPassword)
    host := fmt.Sprintf("%s:%s", c.DBHost, c.DBPort)
    u := url.URL{
        Scheme:   "postgres",
        User:     user,
        Host:     host,
        Path:     c.DBName,
        RawQuery: "sslmode=disable",
    }
    return u.String()
}

func getEnv(k, def string) string {
    if v := os.Getenv(k); v != "" {
        return v
    }
    return def
}