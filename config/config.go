package config

import (
	"log"

	"github.com/spf13/viper"
)

// Config holds all configuration for the application
// Values are read from environment variables or .env file
type Config struct {
	// Server settings
	Name    string `mapstructure:"APP_NAME"`
	Port    int    `mapstructure:"PORT"`
	Host    string `mapstructure:"HOST"`
	AppEnv  string `mapstructure:"ENVIRONMENT"`
	Version string `mapstructure:"APP_VERSION"`

	// Database settings
	DBHost     string `mapstructure:"DB_HOST"`
	DBPort     int    `mapstructure:"DB_PORT"`
	DBUser     string `mapstructure:"DB_USER"`
	DBPassword string `mapstructure:"DB_PASSWORD"`
	DBName     string `mapstructure:"DB_NAME"`

	// Redis settings
	RedisHost     string `mapstructure:"REDIS_HOST"`
	RedisPort     int    `mapstructure:"REDIS_PORT"`
	RedisPassword string `mapstructure:"REDIS_PASSWORD"`
	RedisDB       int    `mapstructure:"REDIS_DB"`

	// Auth settings
	TokenSymmetricKey string `mapstructure:"TOKEN_SYMMETRIC_KEY"`
	AccessTokenTTL    int    `mapstructure:"ACCESS_TOKEN_TTL_MINUTES"`
	RefreshTokenTTL   int    `mapstructure:"REFRESH_TOKEN_TTL_HOURS"`
}

// AppConfig is the global configuration instance
var AppConfig Config

// Initialize loads configuration from .env file and environment variables
func Initialize() {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()

	// Set default values
	viper.SetDefault("APP_NAME", "RealEstate API")
	viper.SetDefault("PORT", 8080)
	viper.SetDefault("HOST", "0.0.0.0")
	viper.SetDefault("ENVIRONMENT", "development")
	viper.SetDefault("APP_VERSION", "1.0.0")
	viper.SetDefault("ACCESS_TOKEN_TTL_MINUTES", 15)
	viper.SetDefault("REFRESH_TOKEN_TTL_HOURS", 24)

	// Read config file (optional - env vars take precedence)
	if err := viper.ReadInConfig(); err != nil {
		log.Printf("Config file not found, using environment variables: %v", err)
	}

	// Unmarshal into struct
	if err := viper.Unmarshal(&AppConfig); err != nil {
		log.Fatalf("Failed to unmarshal config: %v", err)
	}

	log.Printf("Configuration loaded: %s (env: %s, port: %d)",
		AppConfig.Name, AppConfig.AppEnv, AppConfig.Port)
}
