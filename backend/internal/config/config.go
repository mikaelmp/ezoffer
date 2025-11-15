package config

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Config holds all configuration for the application
type Config struct {
	Server       ServerConfig       `yaml:"server"`
	Database     DatabaseConfig     `yaml:"database"`
	Auth         AuthConfig         `yaml:"auth"`
	CORS         CORSConfig         `yaml:"cors"`
	Logging      LoggingConfig      `yaml:"logging"`
	RateLimiting RateLimitingConfig `yaml:"rate_limiting"`
}

// ServerConfig holds HTTP server configuration
type ServerConfig struct {
	Port            int           `yaml:"port"`
	Host            string        `yaml:"host"`
	ReadTimeout     time.Duration `yaml:"read_timeout"`
	WriteTimeout    time.Duration `yaml:"write_timeout"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout"`
}

// DatabaseConfig holds database connection configuration
type DatabaseConfig struct {
	Driver          string        `yaml:"driver"`
	Host            string        `yaml:"host"`
	Port            int           `yaml:"port"`
	Database        string        `yaml:"database"`
	User            string        `yaml:"user"`
	Password        string        `yaml:"password"`
	SSLMode         string        `yaml:"ssl_mode"`
	MaxOpenConns    int           `yaml:"max_open_conns"`
	MaxIdleConns    int           `yaml:"max_idle_conns"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime"`
}

// AuthConfig holds authentication configuration
type AuthConfig struct {
	GoogleClientID     string        `yaml:"google_client_id"`
	GoogleClientSecret string        `yaml:"google_client_secret"`
	SessionDuration    time.Duration `yaml:"session_duration"`
	SessionSecret      string        `yaml:"session_secret"`
}

// CORSConfig holds CORS configuration
type CORSConfig struct {
	AllowedOrigins []string `yaml:"allowed_origins"`
	AllowedMethods []string `yaml:"allowed_methods"`
	AllowedHeaders []string `yaml:"allowed_headers"`
	MaxAge         int      `yaml:"max_age"`
}

// LoggingConfig holds logging configuration
type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
	Output string `yaml:"output"`
}

// RateLimitingConfig holds rate limiting configuration
type RateLimitingConfig struct {
	Enabled     bool `yaml:"enabled"`
	DefaultRPM  int  `yaml:"default_rpm"`
	AutofillRPM int  `yaml:"autofill_rpm"`
	AuthRPM     int  `yaml:"auth_rpm"`
}

// ConnectionString builds a PostgreSQL connection string
func (d *DatabaseConfig) ConnectionString() string {
	// Handle Unix socket connections (Cloud SQL)
	if strings.HasPrefix(d.Host, "/cloudsql/") {
		return fmt.Sprintf("postgres://%s:%s@/%s?host=%s",
			d.User, d.Password, d.Database, d.Host)
	}

	// Standard TCP connection
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		d.User, d.Password, d.Host, d.Port, d.Database, d.SSLMode)

	return connStr
}

// Load reads configuration from YAML files and environment variables
func Load() (*Config, error) {
	cfg := &Config{}

	// Determine config directory
	configDir := "config"
	if dir := os.Getenv("CONFIG_DIR"); dir != "" {
		configDir = dir
	}

	// Load base config
	basePath := filepath.Join(configDir, "config.yaml")
	if err := loadYAMLFile(basePath, cfg); err != nil {
		return nil, fmt.Errorf("failed to load base config: %w", err)
	}

	// Load environment-specific overlay
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "local"
	}

	overlayPath := filepath.Join(configDir, fmt.Sprintf("config.%s.yaml", env))
	if fileExists(overlayPath) {
		if err := loadYAMLFile(overlayPath, cfg); err != nil {
			return nil, fmt.Errorf("failed to load overlay config: %w", err)
		}
	}

	// Substitute environment variables
	if err := substituteEnvVars(cfg); err != nil {
		return nil, fmt.Errorf("failed to substitute env vars: %w", err)
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return cfg, nil
}

// loadYAMLFile reads a YAML file and unmarshals it into the config struct
func loadYAMLFile(path string, cfg *Config) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	return yaml.Unmarshal(data, cfg)
}

// fileExists checks if a file exists
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// substituteEnvVars replaces ${VAR:default} patterns with environment variable values
func substituteEnvVars(cfg *Config) error {
	// Use reflection to walk through the config struct
	// For simplicity, we'll manually handle each field that needs substitution

	// Database
	cfg.Database.Host = expandEnv(cfg.Database.Host)
	cfg.Database.Database = expandEnv(cfg.Database.Database)
	cfg.Database.User = expandEnv(cfg.Database.User)
	cfg.Database.Password = expandEnv(cfg.Database.Password)
	cfg.Database.SSLMode = expandEnv(cfg.Database.SSLMode)

	// Expand port (handle both string and int from YAML)
	if portStr := os.Getenv("POSTGRES_PORT"); portStr != "" {
		if port, err := strconv.Atoi(portStr); err == nil {
			cfg.Database.Port = port
		}
	}

	// Auth
	cfg.Auth.GoogleClientID = expandEnv(cfg.Auth.GoogleClientID)
	cfg.Auth.GoogleClientSecret = expandEnv(cfg.Auth.GoogleClientSecret)
	cfg.Auth.SessionSecret = expandEnv(cfg.Auth.SessionSecret)

	// CORS - expand each origin
	for i, origin := range cfg.CORS.AllowedOrigins {
		cfg.CORS.AllowedOrigins[i] = expandEnv(origin)
	}

	// Logging
	cfg.Logging.Level = expandEnv(cfg.Logging.Level)
	cfg.Logging.Format = expandEnv(cfg.Logging.Format)
	cfg.Logging.Output = expandEnv(cfg.Logging.Output)

	return nil
}

// expandEnv expands environment variables in the format ${VAR:default}
func expandEnv(s string) string {
	// Pattern: ${VAR_NAME:default_value} or ${VAR_NAME}
	re := regexp.MustCompile(`\$\{([A-Z_][A-Z0-9_]*):?([^}]*)\}`)

	return re.ReplaceAllStringFunc(s, func(match string) string {
		parts := re.FindStringSubmatch(match)
		if len(parts) < 2 {
			return match
		}

		varName := parts[1]
		defaultValue := ""
		if len(parts) > 2 {
			defaultValue = parts[2]
		}

		if val := os.Getenv(varName); val != "" {
			return val
		}

		return defaultValue
	})
}

// Validate checks that required configuration fields are set
func (c *Config) Validate() error {
	// Server validation
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}

	// Database validation
	if c.Database.Driver == "" {
		return fmt.Errorf("database driver is required")
	}
	if c.Database.Host == "" {
		return fmt.Errorf("database host is required")
	}
	if c.Database.Database == "" {
		return fmt.Errorf("database name is required")
	}
	if c.Database.User == "" {
		return fmt.Errorf("database user is required")
	}
	if c.Database.Password == "" {
		return fmt.Errorf("database password is required")
	}

	// Auth validation (can be optional for development)
	// In production, these should be required

	// Logging validation
	validLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
	if !validLevels[c.Logging.Level] {
		return fmt.Errorf("invalid log level: %s (must be debug, info, warn, or error)", c.Logging.Level)
	}

	validFormats := map[string]bool{"json": true, "text": true}
	if !validFormats[c.Logging.Format] {
		return fmt.Errorf("invalid log format: %s (must be json or text)", c.Logging.Format)
	}

	return nil
}
