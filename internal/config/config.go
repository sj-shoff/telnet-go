package config

import (
	"fmt"
	"log"
	"time"
)

// Config содержит параметры telnet клиента
type Config struct {
	Host    string
	Port    string
	Timeout time.Duration
}

// MustLoad загружает конфигурацию, парсит флаги и валидирует параметры
// В случае ошибки завершает программу
func MustLoad() *Config {
	cfg := &Config{}
	cfg.parse()

	if err := cfg.validate(); err != nil {
		log.Fatalf("Invalid configuration: %v", err)
	}

	return cfg
}

// validate проверяет корректность конфигурации
func (c *Config) validate() error {
	if c.Host == "" {
		return fmt.Errorf("host cannot be empty")
	}

	if c.Port == "" {
		return fmt.Errorf("port cannot be empty")
	}

	if c.Timeout <= 0 {
		return fmt.Errorf("timeout must be positive, got: %v", c.Timeout)
	}

	return nil
}

// Address возвращает полный адрес в формате host:port
func (c *Config) Address() string {
	return fmt.Sprintf("%s:%s", c.Host, c.Port)
}

// String возвращает строковое представление конфигурации
func (c *Config) String() string {
	return fmt.Sprintf("host: %s, port: %s, timeout: %v",
		c.Host, c.Port, c.Timeout)
}
