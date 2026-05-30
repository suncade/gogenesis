package config

import (
	"fmt"

	"github.com/spf13/viper"
)

type Config struct {
	DBDriver          string `mapstructure:"DB_DRIVER"`
	DBUsername        string `mapstructure:"DB_USERNAME"`
	DBPassword        string `mapstructure:"DB_PASSWORD"`
	DBName            string `mapstructure:"DB_NAME"`
	DBHost            string `mapstructure:"DB_HOST"`
	DBPort            int    `mapstructure:"DB_PORT"`
	DBSslMode         string `mapstructure:"DB_SSL_MODE"`
	DBEnableDebug     bool   `mapstructure:"DB_ENABLE_DEBUG"`
	DBMaxIdleConn     int    `mapstructure:"DB_MAX_IDLE_CONN"`
	DBMaxOpenConn     int    `mapstructure:"DB_MAX_OPEN_CONN"`
	DBMaxConnLifetime int    `mapstructure:"DB_MAX_CONN_LIFETIME"`
}

func Load() Config {
	viper.SetConfigFile(".env")
	if err := viper.ReadInConfig(); err != nil {
		panic(err)
	}

	conf := Config{}
	if err := viper.Unmarshal(&conf); err != nil {
		panic(err)
	}

	return conf
}

func (c *Config) GetPostgresDSN() string {
	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s",
		c.DBHost,
		c.DBUsername,
		c.DBPassword,
		c.DBName,
		c.DBPort,
		c.DBSslMode,
	)
}
