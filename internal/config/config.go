package config

import (
	"fmt"
	"os"
)

// Config holds all configuration for the DynamoDB comparison application
type Config struct {
	AWSRegion           string
	TablePrefix         string
	SingleTableName     string
	UsersTableName      string
	UserEventsTableName string
	UserPrefsTableName  string
	UseLocalDynamoDB    bool
	LocalEndpoint       string
	SkipCleanup         bool
}

// LoadConfig loads configuration from environment variables with sensible defaults
func LoadConfig() *Config {
	useLocal := os.Getenv("USE_LOCAL_DYNAMODB") == "true"
	skipCleanup := os.Getenv("SKIP_CLEANUP") == "true"

	cfg := &Config{
		AWSRegion:           getEnvOrDefault("AWS_REGION", "us-east-1"),
		TablePrefix:         getEnvOrDefault("TABLE_PREFIX", "comparison"),
		SingleTableName:     getEnvOrDefault("SINGLE_TABLE_NAME", "comparison-single-table"),
		UsersTableName:      getEnvOrDefault("USERS_TABLE_NAME", "comparison-users"),
		UserEventsTableName: getEnvOrDefault("USER_EVENTS_TABLE_NAME", "comparison-user-events"),
		UserPrefsTableName:  getEnvOrDefault("USER_PREFS_TABLE_NAME", "comparison-user-preferences"),
		UseLocalDynamoDB:    useLocal,
		LocalEndpoint:       getEnvOrDefault("LOCAL_ENDPOINT", "http://localhost:8000"),
		SkipCleanup:         skipCleanup,
	}

	return cfg
}

// GetEndpoint returns the appropriate DynamoDB endpoint based on configuration
func (c *Config) GetEndpoint() string {
	if c.UseLocalDynamoDB {
		return c.LocalEndpoint
	}
	return "" // Empty string means use default AWS endpoint
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.AWSRegion == "" {
		return fmt.Errorf("AWS region is required")
	}
	if c.SingleTableName == "" {
		return fmt.Errorf("single table name is required")
	}
	if c.UsersTableName == "" || c.UserEventsTableName == "" || c.UserPrefsTableName == "" {
		return fmt.Errorf("all multi-table names are required")
	}
	return nil
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
