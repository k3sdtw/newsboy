package config

import (
	"errors"

	"github.com/spf13/viper"
)

type ProviderConfig struct {
	Name       string `mapstructure:"name"`
	Model      string `mapstructure:"model"`
	OllamaHost string `mapstructure:"ollama_host"`
}

type ScraperConfig struct {
	TimeoutSeconds int `mapstructure:"timeout_seconds"`
}

type Config struct {
	Provider  ProviderConfig `mapstructure:"provider"`
	Scraper   ScraperConfig  `mapstructure:"scraper"`
	OutputDir string         `mapstructure:"output_dir"`
}

func Load() (*Config, error) {
	viper.SetConfigName(".newsboy")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	viper.SetDefault("provider.name", "ollama")
	viper.SetDefault("provider.model", "EEVE-Korean-Instruct-10.8B")
	viper.SetDefault("provider.ollama_host", "http://localhost:11434")
	viper.SetDefault("output_dir", "./output")
	viper.SetDefault("scraper.timeout_seconds", 30)

	viper.BindEnv("provider.ollama_host", "OLLAMA_HOST")
	viper.BindEnv("provider.huggingface_token", "HUGGINGFACE_TOKEN")

	if err := viper.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) {
			return nil, err
		}
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
