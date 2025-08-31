package config

import (
	"fmt"
	"os"
	"strconv"
)

type AppConfig struct {
	Mode     string
	HTTPAddr string
}

type DBConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
}

func getenv(key, def string) string { if v := os.Getenv(key); v != "" { return v }; return def }
func getenvInt(key string, def int) int { if v := os.Getenv(key); v != "" { if i,err:=strconv.Atoi(v); err==nil { return i } }; return def }

func LoadAppConfig() AppConfig {
	return AppConfig{ Mode: getenv("APP_MODE", "server"), HTTPAddr: getenv("HTTP_ADDR", ":8080") }
}

func LoadDBConfig() DBConfig {
	return DBConfig{
		Host: getenv("DB_HOST", "localhost"),
		Port: getenvInt("DB_PORT", 5432),
		User: getenv("DB_USER", "postgres"),
		Password: getenv("DB_PASSWORD", "postgres"),
		Name: getenv("DB_NAME", "app"),
		SSLMode: getenv("DB_SSLMODE", "disable"),
	}
}

func (c DBConfig) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s", c.User, c.Password, c.Host, c.Port, c.Name, c.SSLMode)
}