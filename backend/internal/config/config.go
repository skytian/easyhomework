package config

import "os"

type Config struct {
	DBHost     string
	DBPort     string
	DBUsername string
	DBPassword string
	DBDatabase string
	JWTSecret  string
	AIAPIKey   string
	Port       string
}

func Load() *Config {
	return &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUsername: getEnv("DB_USERNAME", "root"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBDatabase: getEnv("DB_DATABASE", "easyhomework"),
		JWTSecret:  getEnv("JWT_SECRET", "your-secret-key"),
		AIAPIKey:   getEnv("AI_API_KEY", ""),
		Port:       getEnv("PORT", "8080"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
