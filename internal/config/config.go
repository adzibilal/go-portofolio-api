package config

import (
	"os"
	"strconv"
)

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	Type     string
}

type ServerConfig struct {
	Host string
	Port string
}

type JWTConfig struct {
	Secret string
	Expiry string
}

type CORSConfig struct {
	AllowedOrigins string
}

func GetDatabaseConfig() DatabaseConfig {
	return DatabaseConfig{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnv("DB_PORT", "3306"),
		User:     getEnv("DB_USER", "root"),
		Password: getEnv("DB_PASSWORD", ""),
		Name:     getEnv("DB_NAME", "portfolio_db"),
		Type:     getEnv("DB_TYPE", "mysql"),
	}
}

func GetServerConfig() ServerConfig {
	return ServerConfig{
		Host: getEnv("SERVER_HOST", "localhost"),
		Port: getEnv("SERVER_PORT", "8080"),
	}
}

func GetJWTConfig() JWTConfig {
	return JWTConfig{
		Secret: getEnv("JWT_SECRET", "your-secret-key"),
		Expiry: getEnv("JWT_EXPIRY", "24h"),
	}
}

func GetCORSConfig() CORSConfig {
	return CORSConfig{
		AllowedOrigins: getEnv("ALLOWED_ORIGINS", "http://localhost:3000"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
} 