package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Database   DatabaseConfig
	Aggregator AggregatorConfig
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
}

type AggregatorConfig struct {
	IntervalMinutes int
	WorkersCount    int
}

func Load() (*Config, error) {
	cfg := &Config{
		Database: DatabaseConfig{
			Host:     getEnv("POSTGRES_HOST", "localhost"),
			Port:     getEnvAsInt("POSTGRES_PORT", 5432),
			User:     getEnv("POSTGRES_USER", "postgres"),
			Password: getEnv("POSTGRES_PASSWORD", "changeme"),
			DBName:   getEnv("POSTGRES_DBNAME", "rsshub"),
		},
		Aggregator: AggregatorConfig{
			IntervalMinutes: parseInterval(getEnv("CLI_APP_TIMER_INTERVAL", "3m")),
			WorkersCount:    getEnvAsInt("CLI_APP_WORKERS_COUNT", 3),
		},
	}

	return cfg, nil
}

func (c *DatabaseConfig) ConnectionString() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		c.Host, c.Port, c.User, c.Password, c.DBName)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

func parseInterval(s string) int {
	s = strings.TrimSpace(s)
	if len(s) < 2 {
		return 3
	}

	numStr := s[:len(s)-1]
	unit := s[len(s)-1]

	num, err := strconv.Atoi(numStr)
	if err != nil {
		return 3
	}

	switch unit {
	case 'm', 'M':
		return num
	case 'h', 'H':
		return num * 60
	default:
		return 3
	}
}
