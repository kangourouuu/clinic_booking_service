package dbinit

import (
	"backend/internal/infrastructure/db"
	"backend/internal/infrastructure/rabbitmq"
	"backend/internal/infrastructure/redis"
	"backend/pkg/config"
	"fmt"
	"os"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

var RedisClient redis.RedisConnection
var RabbitMQClient *rabbitmq.RabbitMQClient

func InitDatabase() error {
	if !config.AppConfig.Main.DB { // false
		logrus.Errorf("Database is not enable")
	}

	if err := viper.BindEnv("db.password", "DB_PASSWORD"); err != nil {
		return fmt.Errorf("failed to bind DB_PASSWORD: %w", err)
	}

	databaseConfig := db.DatabaseConfig{
		DSN:          os.Getenv("DATABASE_URL"),
		Driver:       "postgresql",
		Host:         viper.GetString("db.host"),
		Port:         viper.GetInt("db.port"),
		Username:     viper.GetString("db.username"),
		Password:     viper.GetString("db.password"),
		DB:           viper.GetString("db.database"),
		SSLMode:      viper.GetString("db.sslmode"),
		PoolSize:     20,
		Timeout:      30 * time.Second,
		DialTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		ReadTimeout:  30 * time.Second,
		IdleTimeout:  30 * time.Second,
	}
	db.DatabaseClient = db.NewDatabaseClient(databaseConfig)

	return nil
}

func InitRedis() (*redis.RedisClient, error) {
	if !config.AppConfig.Main.Redis {
		logrus.Errorf("Redis is not enable")
	}

	// Check for REDIS_URL environment variable first
	redisURL := os.Getenv("REDIS_URL")

	redisCfg := redis.RedisConfig{
		URL:          redisURL,
		Address:      viper.GetString("redis.addr"),
		Password:     viper.GetString("redis.password"),
		DB:           viper.GetInt("redis.db"),
		Poolsize:     10,
		MinIdleConn:  10,
		DialTimeout:  30 * time.Second,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	redisClient, err := redis.NewRedisClient(redisCfg)
	if err != nil {
		return nil, err
	}

	return redisClient, nil
}

func InitRabbitMQ() (*rabbitmq.RabbitMQClient, error) {
	if !config.AppConfig.Main.RabbitMQ {
		logrus.Errorf("RabbitMQ is not enabled")
		return nil, fmt.Errorf("RabbitMQ is disabled in config")
	}

	// Check for RABBITMQ_URL environment variable first
	rabbitmqURL := os.Getenv("RABBITMQ_URL")

	rabbitmqCfg := &rabbitmq.RabbitConfig{
		URL:      rabbitmqURL,
		User:     viper.GetString("rabbitmq.username"),
		Password: viper.GetString("rabbitmq.password"),
		Host:     viper.GetString("rabbitmq.host"),
		Port:     viper.GetInt("rabbitmq.port"),
	}

	if rabbitmqURL != "" {
		logrus.Info("Connecting to RabbitMQ using RABBITMQ_URL environment variable")
	} else {
		logrus.Infof("Connecting to RabbitMQ at %s:%d", rabbitmqCfg.Host, rabbitmqCfg.Port)
	}

	rabbitmqClient := rabbitmq.NewRabbitMQ(*rabbitmqCfg)
	if rabbitmqClient == nil {
		return nil, fmt.Errorf("failed to create RabbitMQ connection")
	}

	RabbitMQClient = rabbitmqClient
	return RabbitMQClient, nil
}
