package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
	"github.com/spf13/viper"
)

type MainConfig struct {
	Port     string `mapstructure:"port"`
	LogType  string `mapstructure:"log_type"`
	LogFile  string `mapstructure:"log_file"`
	DB       bool   `mapstructure:"database"`
	Redis    bool   `mapstructure:"redis"`
	RabbitMQ bool   `mapstructure:"rabbitmq"`
}

type Config struct {
	Dir  string     `env:"CONFIG_DIR" envDefault:"config/config.production.yaml"`
	Main MainConfig `mapstructure:"main"`
}

var AppConfig Config

func InitConfig() error {
	if err := env.Parse(&AppConfig); err != nil {
		return fmt.Errorf("failed to parse config: %w", err)
	}

	viper.SetConfigFile(AppConfig.Dir)
	if err := viper.ReadInConfig(); err != nil {
		return fmt.Errorf("failed to read config file %s: %w", AppConfig.Dir, err)
	}

	AppConfig.Main.Port = viper.GetString("main.port")
	AppConfig.Main.LogType = viper.GetString("main.log_type")
	AppConfig.Main.LogFile = viper.GetString("main.log_file")
	AppConfig.Main.DB = viper.GetBool("main.database")
	AppConfig.Main.Redis = viper.GetBool("main.redis")
	AppConfig.Main.RabbitMQ = viper.GetBool("main.rabbitmq")

	return nil
}
