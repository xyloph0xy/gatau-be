package config

import (
	"github.com/rs/zerolog"

	"github.com/xyloph0xy/gatau-be/internal/env"
)

type Swagger struct {
	Host      string
	BasePath  string
	IsEnabled bool
}

type Config struct {
	AppPort string
	Db      DbConfig
	Swagger Swagger
}

func NewConfig(log *zerolog.Logger) *Config {
	dbConfig := DbConfig{
		Addr:            env.GetString("DB_ADDR", ""),
		MigratorDriver:  env.GetString("DB_MIGRATOR_DRIVER", "postgres"),
		Username:        env.GetString("DB_USERNAME", ""),
		Password:        env.GetString("DB_PASSWORD", ""),
		Name:            env.GetString("DB_NAME", ""),
		Host:            env.GetString("DB_HOST", "localhost"),
		Port:            env.GetString("DB_PORT", "5432"),
		SSLMode:         env.GetString("DB_SSLMODE", "disable"),
		MaxOpenConn:     env.GetInt("DB_MAX_OPEN_CONNS", 30),
		MaxIdleConn:     env.GetInt("DB_MAX_IDLE_CONNS", 30),
		MaxIdleTime:     env.GetInt("DB_MAX_IDLE_TIME", 15),
		MaxLifetime:     env.GetInt("DB_MAX_LIFETIME", 60),
		MaxConnWaitTime: env.GetInt("DB_MAX_CONN_WAIT_TIME", 1),
		MaxConnLifetime: env.GetInt("DB_MAX_CONN_LIFETIME", 3600),
		MaxConnIdleTime: env.GetInt("DB_MAX_CONN_IDLE_TIME", 60),
	}

	swagger := Swagger{
		Host:      env.GetString("SWAGGER_HOST", ""),
		BasePath:  env.GetString("SWAGGER_BASE_PATH", ""),
		IsEnabled: env.GetBool("SWAGGER_ENABLED", false),
	}

	// Application config load
	config := &Config{
		AppPort: env.GetString("APP_PORT", ":8080"),
		Db:      dbConfig,
		Swagger: swagger,
	}

	log.Info().Msgf("Config loaded: %+v", config)

	return config
}
