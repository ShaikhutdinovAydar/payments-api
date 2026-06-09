// Package config
package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	DB           DBConfig     `mapstructure:"db"`
	Server       ServerConfig `mapstructure:"server"`
	Log          LogConfig    `mapstructure:"log"`
	CurrencyAPI  CurrencyAPI  `mapstructure:"currency_api"`
	Kafka        KafkaConfig  `mapstructure:"kafka"`
	Redis        RedisConfig  `mapstructure:"redis"`
	Cache        CacheConfig  `mapstructure:"cache"`
	RelayService RelayService `mapstructure:"relay_service"`
}

type RelayService struct {
	Workers    int `mapstructure:"workers"`
	MaxRetries int `mapstructure:"max_retries"`
}

type CurrencyAPI struct {
	APIKey  string `mapstructure:"api_key"`
	BaseURL string `mapstructure:"base_url"`
}

type KafkaConfig struct {
	Brokers []string `mapstructure:"brokers"`
	Topic   string   `mapstructure:"topic"`
}

type DBConfig struct {
	Host           string `mapstructure:"host"`
	Port           string `mapstructure:"port"`
	User           string `mapstructure:"user"`
	Password       string `mapstructure:"password"`
	DBName         string `mapstructure:"dbname"`
	SSLMode        string `mapstructure:"sslmode"`
	MigrationsPath string `mapstructure:"migrations_path"`
}

type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type CacheConfig struct {
	PaymentTTL time.Duration `mapstructure:"ttl"`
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
		d.User,
		d.Password,
		d.DBName,
		d.SSLMode,
	)
}

func Load() (*Config, error) {
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	viper.AutomaticEnv()

	viper.SetDefault("log.level", "info")
	viper.SetDefault("db.sslmode", "disable")
	viper.SetDefault("server.port", "8080")

	viper.SetDefault("redis.addr", "redis:6379")
	viper.SetDefault("redis.password", "")
	viper.SetDefault("redis.db", 0)

	viper.SetDefault("cache.ttl", "10m")

	viper.SetDefault("relay_service.workers", 5)
	viper.SetDefault("relay_service.max_retries", 5)

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}

	var cfg Config

	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	if len(cfg.Kafka.Brokers) == 1 {
		cfg.Kafka.Brokers = strings.Split(cfg.Kafka.Brokers[0], ",")
	}
	for i := range cfg.Kafka.Brokers {
		cfg.Kafka.Brokers[i] = strings.TrimSpace(cfg.Kafka.Brokers[i])
	}

	if cfg.Cache.PaymentTTL == 0 {
		cfg.Cache.PaymentTTL = 10 * time.Minute
	}
	required := []struct {
		name string
		val  string
	}{
		{"CURRENCY_API_KEY", cfg.CurrencyAPI.APIKey},
		{"BASE_URL", cfg.CurrencyAPI.BaseURL},
		{"DB_HOST", cfg.DB.Host},
		{"DB_PORT", cfg.DB.Port},
		{"DB_USERNAME", cfg.DB.User},
		{"DB_PASSWORD", cfg.DB.Password},
		{"DB_DBNAME", cfg.DB.DBName},
		{"DB_MIGRATIONS_PATH", cfg.DB.MigrationsPath},
		{"SERVER_PORT", cfg.Server.Port},
		{"KAFKA_TOPIC", cfg.Kafka.Topic},
		{"REDIS_ADDR", cfg.Redis.Addr},
	}
	for _, r := range required {
		if r.val == "" {
			return nil, fmt.Errorf("%s is required", r.name)
		}
	}
	if len(cfg.Kafka.Brokers) == 0 || cfg.Kafka.Brokers[0] == "" {
		return nil, fmt.Errorf("KAFKA_BROKERS is required")
	}

	return &cfg, nil
}
