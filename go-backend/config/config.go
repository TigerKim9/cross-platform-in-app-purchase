package config

import (
	"os"
	"strings"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Apple    AppleConfig
	Google   GoogleConfig
	CORS     CORSConfig
}

type ServerConfig struct {
	Port string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	Name     string
	User     string
	Password string
}

type AppleConfig struct {
	ProductionURL string
	SandboxURL    string
	SharedSecret  string
}

type GoogleConfig struct {
	ServiceAccountKeyPath string
	PackageName           string
}

type CORSConfig struct {
	AllowedOrigins []string
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			Name:     getEnv("DB_NAME", "iap_db"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"),
		},
		Apple: AppleConfig{
			ProductionURL: "https://buy.itunes.apple.com/verifyReceipt",
			SandboxURL:    "https://sandbox.itunes.apple.com/verifyReceipt",
			SharedSecret:  getEnv("APPLE_SHARED_SECRET", ""),
		},
		Google: GoogleConfig{
			ServiceAccountKeyPath: getEnv("GOOGLE_SERVICE_ACCOUNT_KEY_PATH", ""),
			PackageName:           getEnv("GOOGLE_PACKAGE_NAME", ""),
		},
		CORS: CORSConfig{
			AllowedOrigins: strings.Split(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000"), ","),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
