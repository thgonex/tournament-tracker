package core_config

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type LoggerConfig struct {
	Level  string `envconfig:"LOGGER_LEVEL" required:"true"`
	Folder string `envconfig:"LOGGER_FOLDER" required:"true"`
}

type DBConfig struct {
	Host string `envconfig:"DB_HOST" default:"db"`
	Port string `envconfig:"DB_PORT" default:"5432"`
	User string `envconfig:"DB_USER" required:"true"`
	Password string `envconfig:"DB_PASSWORD" required:"true"`
	Name string `envconfig:"DB_NAME" required:"true"`
	SSLMode string `envconfig:"DB_SSLMODE" default:"disable"`
	Timezone string `envconfig:"DB_TIMEZONE" default:"UTC"`
}

type Config struct {
	DB DBConfig
	Logger LoggerConfig
}

func NewConfig() (Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return Config{}, fmt.Errorf("process config: %v", err)
	}

	return cfg, nil
}