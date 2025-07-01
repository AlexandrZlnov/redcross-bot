package auth

import (
	"fmt"
	"time"

	"rrc-bot/internal/logger"

	"github.com/spf13/viper"
)

type AuthConfig struct {
	JWTSecret     string        `mapstructure:"jwt_secret"`
	AccessExpire  time.Duration `mapstructure:"access_expire_min"`
	RefreshExpire time.Duration `mapstructure:"access_expire_hour"`
}

func LoadAuthConfig() (*AuthConfig, error) {
	viper.SetConfigName("cfg")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("../../../app") // заменить на переменную или добавить флаг с дефолтным значением при запуске ar configDir = flag.String("config", "./app", "Path to config dir")
	//viper.AutomaticEnv()
	//viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	viper.SetDefault("auth.access_expire_min", 30*time.Minute)
	viper.SetDefault("auth.access_expire_hour", 240*time.Hour)

	if err := viper.ReadInConfig(); err != nil {
		logger.Error("Failed to raed config", err)
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)

	}

	var cfg AuthConfig
	if err := viper.Unmarshal(&cfg); err != nil {
		logger.Error("Failed to unmarshal config", err)
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	logger.Info("Config loaded successfully")
	return &cfg, nil

}
