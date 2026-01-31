package config

import (
	"fmt"
	"log"
	"os"

	"github.com/spf13/viper"
)

// type Config struct {
// 	Dummy_API string
// }

// func LoadConfig() *Config {
// 	// Load .env file
// 	err := godotenv.Load(".secrets/.env.local")
// 	if err != nil {
// 		log.Fatal("Error loading .env file")
// 	}

// 	// Return Config struct populated with env vars
// 	return &Config{
// 		Dummy_API: os.Getenv("DUMMY_API"),
// 	}
// }

//************************************

type Config struct {
	DB_HOST     string `mapstructure:"DB_HOST"`
	DB_PORT     string `mapstructure:"DB_PORT"`
	DB_USER     string `mapstructure:"DB_USER"`
	DB_PASSWORD string `mapstructure:"DB_PASSWORD"`
	DB_NAME     string `mapstructure:"DB_NAME"`
	DB_SSLMODE  string `mapstructure:"DB_SSLMODE"`
	APP_ENV     string `mapstructure:"APP_ENV"`
	APP_PORT    string `mapstructure:"APP_PORT"`
	Dummy_API   string
}

func LoadConfig() (*Config, error) {

	config := &Config{
		Dummy_API: os.Getenv("DUMMY_API"),
	}

	// env := "local"

	// envConfigFileName := fmt.Sprintf(".env.%s", env)
	envConfigFileName := ".env.local"

	viper.AutomaticEnv()

	viper.AddConfigPath("./.secrets")
	viper.SetConfigName(envConfigFileName)
	viper.SetConfigType("env")

	err := viper.ReadInConfig()
	if err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			log.Println("Config file not found. Using environment variables.")
		} else {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}

	err = viper.Unmarshal(&config)

	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return config, nil
}
