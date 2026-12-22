package config

import (
	"os"
	"strings"
)

type Config struct {
	Host        string
	Port        string
	ServiceName string
}

func FromEnvironment() Config {
	return Config{
		Host:        environmentOrDefault("APP_HOST", "0.0.0.0"),
		Port:        environmentOrDefault("APP_PORT", "8080"),
		ServiceName: environmentOrDefault("SERVICE_NAME", "go-primary-stack"),
	}
}

func (c Config) Address() string {
	return c.Host + ":" + c.Port
}

func environmentOrDefault(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
