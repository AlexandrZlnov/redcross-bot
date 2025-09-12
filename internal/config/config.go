package config

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/viper"
)

const (
	envProd     = "prod"
	envLocal    = "local"
	defaultPath = "./app"
)

type Config struct {
	Server   ServerConfig
	Postgres PostgresConfig
	Telegram TelegramConfig
	Logger   LoggerConfig
	Cron     CronConfig
	Audit    AuditConfig
	Auth     AuthConfig
}

type ServerConfig struct {
	Port         int    `mapstructure:"port"`
	Host         string `mapstructure:"host"`
	FrontendHOST string `mapstructure:"frontend_host"`
	FrontendPort int    `mapstructure:"frontend_port"`
}

type PostgresConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"dbname"`
}

type TelegramConfig struct {
	BotToken    string `mapstructure:"bot_token"`
	WebhookURL  string `mapstructure:"webhook_url"`
	AdminChatID int64  `mapstructure:"admin_chat_id"`
}

type LoggerConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
	Output string `mapstructure:"output"`
}

type CronConfig struct {
	Schedule string `mapstructure:"schedule"`
	Timezone string `mapstructure:"timezone"`
}

type AuditConfig struct {
	Enabled       bool `mapstructure:"enabled"`
	RetentionDays int  `mapstructure:"retention_days"`
}

type AuthConfig struct {
	JWTSecret     string        `mapstructure:"jwt_secret"`
	AccessExpire  time.Duration `mapstructure:"access_expire_min"`
	RefreshExpire time.Duration `mapstructure:"refresh_expire_hour"`
}

func LoadConfig() (*Config, error) {
	env := os.Getenv("APP_MODE")
	if env == "" {
		env = envLocal
	}

	cfgName := "config.local"
	if env == envProd {
		cfgName = "config.prod"
	}

	viper.SetConfigName(cfgName)
	viper.AddConfigPath(defaultPath)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("error reading config file: %w", err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	return &config, nil
}

func (s ServerConfig) FrontendURL() string {
	return fmt.Sprintf("http://%s:%d", s.FrontendHOST, s.FrontendPort)
}

func (c *Config) ValidateConfig() error {
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}
	if c.Server.Host == "" {
		return fmt.Errorf("server host not specified")
	}
	if c.Postgres.Host == "" || c.Postgres.DBName == "" {
		return fmt.Errorf("required PostgreSQL parameters not specified")
	}
	if c.Postgres.Port <= 0 || c.Postgres.Port > 65535 {
		return fmt.Errorf("invalid PostgreSQL port: %d", c.Postgres.Port)
	}
	if c.Postgres.User == "" || c.Postgres.Password == "" {
		return fmt.Errorf("postgreSQL username or password not specified")
	}
	if c.Telegram.BotToken == "" {
		return fmt.Errorf("telegram bot token not specified")
	}
	if c.Telegram.WebhookURL == "" {
		return fmt.Errorf("telegram webhook URL not specified")
	}
	if c.Telegram.AdminChatID <= 0 {
		return fmt.Errorf("invalid admin chat ID: %d", c.Telegram.AdminChatID)
	}
	if c.Logger.Level == "" || c.Logger.Format == "" || c.Logger.Output == "" {
		return fmt.Errorf("logging parameters not specified")
	}
	if c.Cron.Schedule == "" || c.Cron.Timezone == "" {
		return fmt.Errorf("cron parameters not specified")
	}
	if c.Audit.RetentionDays <= 0 {
		return fmt.Errorf("invalid audit retention days: %d", c.Audit.RetentionDays)
	}
	if c.Auth.JWTSecret == "" {
		return fmt.Errorf("JWT secret not specified")
	}
	if c.Auth.AccessExpire == 0 || c.Auth.RefreshExpire == 0 {
		return fmt.Errorf("Time durations for tokensnot specified")
	}

	return nil
}
