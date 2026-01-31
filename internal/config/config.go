package config

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	AppName string
	Port    string
	Env     string
}

func Load() *Config {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		log.Println("no .env file, using env variables")
	}

	return &Config{
		AppName: viper.GetString("APP_NAME"),
		Port:    viper.GetString("APP_PORT"),
		Env:     viper.GetString("APP_ENV"),
	}
}
