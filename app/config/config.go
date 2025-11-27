package config

import (
	"fmt"
	"os"
	"time"

	"github.com/go-playground/validator/v10"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `yaml:"server" validate:"required"`
	Database DatabaseConfig `yaml:"database" validate:"required"`
	Kafka    KafkaConfig    `yaml:"kafka" validate:"required"`
	App      AppConfig      `yaml:"app" validate:"required"`
}

type ServerConfig struct {
	Host            string        `yaml:"host" validate:"required"`
	Port            int           `yaml:"port" validate:"required,min=1,max=65535"`
	ReadTimeout     time.Duration `yaml:"read_timeout" validate:"required"`
	WriteTimeout    time.Duration `yaml:"write_timeout" validate:"required"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout" validate:"required"`
}

type DatabaseConfig struct {
	Host            string        `yaml:"host" validate:"required"`
	Port            int           `yaml:"port" validate:"required,min=1,max=65535"`
	User            string        `yaml:"user" validate:"required"`
	Password        string        `yaml:"password" validate:"required"`
	Name            string        `yaml:"name" validate:"required"`
	SSLMode         string        `yaml:"ssl_mode" validate:"required"`
	MaxOpenConns    int           `yaml:"max_open_conns" validate:"min=1"`
	MaxIdleConns    int           `yaml:"max_idle_conns" validate:"min=0"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime" validate:"min=0"`
}

type KafkaConfig struct {
	Brokers           []string      `yaml:"brokers" validate:"required,min=1"`
	GroupID           string        `yaml:"group_id" validate:"required"`
	Topics            []string      `yaml:"topics" validate:"required,min=1"`
	AutoOffsetReset   string        `yaml:"auto_offset_reset" validate:"required"`
	SessionTimeout    time.Duration `yaml:"session_timeout" validate:"required"`
	HeartbeatInterval time.Duration `yaml:"heartbeat_interval" validate:"required"`
	MaxPollInterval   time.Duration `yaml:"max_poll_interval" validate:"required"`
	EnableAutoCommit  bool          `yaml:"enable_auto_commit"`
}

type AppConfig struct {
	Environment    string `yaml:"environment" validate:"required,oneof=development staging production"`
	LogLevel       string `yaml:"log_level" validate:"required,oneof=debug info warn error"`
	MaxOrderAmount int    `yaml:"max_order_amount" validate:"min=0"`
	WorkerCount    int    `yaml:"worker_count" validate:"min=1"`
}

var validate = validator.New()

func LoadConfig(configPath string) (*Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse YAML configs: %w", err)
	}

	if err := validate.Struct(&config); err != nil {
		return nil, fmt.Errorf("configs validation failed: %w", err)
	}

	return &config, nil
}

func (d *DatabaseConfig) GetDSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		d.Host, d.Port, d.User, d.Password, d.Name, d.SSLMode)
}

func (s *ServerConfig) GetServerAddress() string {
	return fmt.Sprintf("%s:%d", s.Host, s.Port)
}
