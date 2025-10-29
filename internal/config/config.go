package config

import (
	"sync"
	"time"
)

// Config хранит глобальные настройки приложения RSSHub
type Config struct {
	DBHost        string
	DBPort        string
	DBUser        string
	DBPassword    string
	DBName        string
	FetchInterval time.Duration // интервал агрегации каналов
	WorkerCount   int           // количество воркеров
	mu            sync.RWMutex
}

// New возвращает конфигурацию с настройками по умолчанию
func New() *Config {
	return &Config{
		DBHost:        "localhost",
		DBPort:        "5432",
		DBUser:        "postgres",
		DBPassword:    "postgres",
		DBName:        "rsshub",
		FetchInterval: 10 * time.Minute,
		WorkerCount:   5,
	}
}

// Load загружает конфигурацию (пока просто возвращает New(), но позже можно расширить)
func Load() *Config {
	return New()
}

// SetInterval позволяет изменить интервал агрегации во время выполнения
func (c *Config) SetInterval(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.FetchInterval = d
}

// SetWorkers позволяет изменить количество воркеров во время выполнения
func (c *Config) SetWorkers(n int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.WorkerCount = n
}

// GetInterval безопасно возвращает текущий интервал
func (c *Config) GetInterval() time.Duration {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.FetchInterval
}

// GetWorkers безопасно возвращает текущее количество воркеров
func (c *Config) GetWorkers() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.WorkerCount
}
