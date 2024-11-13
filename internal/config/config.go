package config

import (
	"errors"
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Database Database `mapstructure:",squash"`
	GRPC     GRPC     `mapstructure:",squash"`
	REST     REST     `mapstructure:",squash"`
	Auth     Auth     `mapstructure:",squash"`
	App      App      `mapstructure:",squash"`
	Logger   Logger   `mapstructure:",squash"`
}

type Database struct {
	URL               string        `mapstructure:"DATABASE_URL"`
	MaxConns          int32         `mapstructure:"DATABASE_MAX_CONNS"`
	MinConns          int32         `mapstructure:"DATABASE_MIN_CONNS"`
	MaxConnLifetime   time.Duration `mapstructure:"DATABASE_MAX_CONN_LIFETIME"`
	MaxConnIdleTime   time.Duration `mapstructure:"DATABASE_MAX_CONN_IDLE_TIME"`
	HealthCheckPeriod time.Duration `mapstructure:"DATABASE_HEALTH_CHECK_PERIOD"`
}

type GRPC struct {
	Address string `mapstructure:"GRPC_SERVER_ADDRESS"`
	Port    int    `mapstructure:"GRPC_SERVER_PORT"`
}

type REST struct {
	Address      string        `mapstructure:"REST_SERVER_ADDRESS"`
	Port         int           `mapstructure:"REST_SERVER_PORT"`
	ReadTimeout  time.Duration `mapstructure:"REST_READ_TIMEOUT"`
	WriteTimeout time.Duration `mapstructure:"REST_WRITE_TIMEOUT"`
	IdleTimeout  time.Duration `mapstructure:"REST_IDLE_TIMEOUT"`
}

type Auth struct {
	Secret        string        `mapstructure:"SECRET"`
	TokenDuration time.Duration `mapstructure:"TOKEN_DURATION"`
}

type App struct {
	Environment         string        `mapstructure:"ENVIRONMENT"`
	ShortCodeLength     int           `mapstructure:"SHORT_CODE_LENGTH"`
	MaxMessageQueueSize int           `mapstructure:"MAX_MESSAGE_QUEUE_SIZE"`
	ShutdownTimeout     time.Duration `mapstructure:"SHUTDOWN_TIMEOUT"`
}

type Logger struct {
	// Level specifies the log level (debug, info, warn, error)
	Level string `mapstructure:"LOG_LEVEL"`
	// Format specifies the log format (json, console)
	Format string `mapstructure:"LOG_FORMAT"`
}

// Load loads configuration settings from a specified file or environment variables.
// If both a configuration file and environment variables are used, environment variables take precedence.
func Load(filePath string) (*Config, error) {
	// Set defaults
	setDefaults()

	viper.SetConfigFile(filePath)
	viper.SetConfigType("env")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	config := &Config{}
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return config, nil
}

func setDefaults() {
	viper.SetDefault("DATABASE_MAX_CONNS", 25)
	viper.SetDefault("DATABASE_MIN_CONNS", 5)
	viper.SetDefault("DATABASE_MAX_CONN_LIFETIME", 1*time.Hour)
	viper.SetDefault("DATABASE_MAX_CONN_IDLE_TIME", 30*time.Minute)
	viper.SetDefault("DATABASE_HEALTH_CHECK_PERIOD", 1*time.Minute)

	viper.SetDefault("GRPC_SERVER_ADDRESS", "0.0.0.0")
	viper.SetDefault("GRPC_SERVER_PORT", 50051)

	viper.SetDefault("REST_SERVER_ADDRESS", "0.0.0.0")
	viper.SetDefault("REST_SERVER_PORT", 8080)
	viper.SetDefault("REST_READ_TIMEOUT", 10*time.Second)
	viper.SetDefault("REST_WRITE_TIMEOUT", 10*time.Second)
	viper.SetDefault("REST_IDLE_TIMEOUT", 120*time.Second)

	viper.SetDefault("TOKEN_DURATION", 24*time.Hour)

	viper.SetDefault("ENVIRONMENT", "development")
	viper.SetDefault("SHORT_CODE_LENGTH", 6)
	viper.SetDefault("MAX_MESSAGE_QUEUE_SIZE", 100)
	viper.SetDefault("SHUTDOWN_TIMEOUT", 30*time.Second)

	viper.SetDefault("LOG_LEVEL", "info")
	viper.SetDefault("LOG_FORMAT", "json")
}

func (c *Config) Validate() error {
	var errs []error

	if c.Database.URL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}
	if c.Database.MaxConns <= 0 {
		errs = append(errs, errors.New("DATABASE_MAX_CONNS must be positive"))
	}
	if c.Database.MinConns < 0 {
		errs = append(errs, errors.New("DATABASE_MIN_CONNS must be non-negative"))
	}
	if c.Database.MinConns > c.Database.MaxConns {
		errs = append(errs, errors.New("DATABASE_MIN_CONNS cannot be greater than DATABASE_MAX_CONNS"))
	}

	if c.GRPC.Port <= 0 || c.GRPC.Port > 65535 {
		errs = append(errs, errors.New("GRPC_SERVER_PORT must be between 1 and 65535"))
	}

	if c.REST.Port <= 0 || c.REST.Port > 65535 {
		errs = append(errs, errors.New("REST_SERVER_PORT must be between 1 and 65535"))
	}

	if c.Auth.Secret == "" {
		errs = append(errs, errors.New("SECRET is required"))
	}
	if len(c.Auth.Secret) < 32 {
		errs = append(errs, errors.New("SECRET must be at least 32 characters"))
	}
	if c.Auth.TokenDuration <= 0 {
		errs = append(errs, errors.New("TOKEN_DURATION must be positive"))
	}

	if c.App.ShortCodeLength <= 0 {
		errs = append(errs, errors.New("SHORT_CODE_LENGTH must be positive"))
	}
	if c.App.MaxMessageQueueSize <= 0 {
		errs = append(errs, errors.New("MAX_MESSAGE_QUEUE_SIZE must be positive"))
	}

	validLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
	if !validLevels[c.Logger.Level] {
		errs = append(errs, fmt.Errorf("LOG_LEVEL must be one of: debug, info, warn, error"))
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	return nil
}

func (c *Config) GetGRPCAddress() string {
	return fmt.Sprintf("%s:%d", c.GRPC.Address, c.GRPC.Port)
}

func (c *Config) GetRESTAddress() string {
	return fmt.Sprintf("%s:%d", c.REST.Address, c.REST.Port)
}
