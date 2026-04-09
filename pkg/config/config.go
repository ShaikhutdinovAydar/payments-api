package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	DB          DBConfig     `mapstructure:"db"`
	Server      ServerConfig `mapstructure:"server"`
	Log         LogConfig    `mapstructure:"log"`
	CurrencyAPI CurrencyAPI  `mapstructure:"currency_api"`
}

type CurrencyAPI struct {
	APIKey  string `mapstructure:"api_key"`
	BaseURL string `mapstructure:"base_url"`
}

type DBConfig struct {
	Host           string `mapstructure:"host"`
	Port           string `mapstructure:"port"`
	Username       string `mapstructure:"username"`
	Password       string `mapstructure:"password"`
	DBName         string `mapstructure:"dbname"`
	SSLMode        string `mapstructure:"sslmode"`
	MigrationsPath string `mapstructure:"migrations_path"`
}

type ServerConfig struct {
	Port string `mapstructure:"port"`
}

type LogConfig struct {
	Level string `mapstructure:"level"`
}

func (d DBConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		d.Host,
		d.Port,
		d.Username,
		d.Password,
		d.DBName,
		d.SSLMode,
	)
}

func Load() (*Config, error) {
	// config.yaml
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}

	// ENV
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	viper.BindEnv("db.host", "DB_HOST")
	viper.BindEnv("db.port", "DB_PORT")
	viper.BindEnv("db.username", "DB_USERNAME")
	viper.BindEnv("db.password", "DB_PASSWORD")
	viper.BindEnv("db.dbname", "DB_DBNAME")
	viper.BindEnv("db.sslmode", "DB_SSLMODE")
	viper.BindEnv("db.migrations_path", "DB_MIGRATIONS_PATH")

	viper.BindEnv("currency_api.api_key", "CURRENCY_API_KEY")
	viper.BindEnv("currency_api.base_url", "CURRENCY_API_BASE_URL")

	viper.BindEnv("server.port", "SERVER_PORT")
	viper.BindEnv("log.level", "LOG_LEVEL")

	viper.SetDefault("log.level", "info")
	viper.SetDefault("db.sslmode", "disable")
	viper.SetDefault("server.port", "8080")

	var cfg Config

	// mapping
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	// validation
	if cfg.CurrencyAPI.APIKey == "" {
		return nil, fmt.Errorf("CURRENCY_API_KEY is required")
	}
	if cfg.CurrencyAPI.BaseURL == "" {
		return nil, fmt.Errorf("BASE_URL is required")
	}
	if cfg.DB.Host == "" {
		return nil, fmt.Errorf("DB_HOST is required")
	}
	if cfg.DB.Port == "" {
		return nil, fmt.Errorf("DB_PORT is required")
	}
	if cfg.DB.Username == "" {
		return nil, fmt.Errorf("DB_USERNAME is required")
	}
	if cfg.DB.Password == "" {
		return nil, fmt.Errorf("DB_PASSWORD is required")
	}
	if cfg.DB.DBName == "" {
		return nil, fmt.Errorf("DB_DBNAME is required")
	}
	if cfg.DB.MigrationsPath == "" {
		return nil, fmt.Errorf("DB_MIGRATIONS_PATH is required")
	}
	if cfg.Server.Port == "" {
		return nil, fmt.Errorf("SERVER_PORT is required")
	}

	return &cfg, nil
}
