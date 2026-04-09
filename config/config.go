package config

import (
	"errors"
	"gopkg.in/yaml.v3"
	"io"
	"log"
	"os"
)

const apiKeyLenMin = 70

type Config struct {
	ApiKeys              []string `yaml:"api_keys"`
	SystemPromptFilePath string   `yaml:"system_prompt_file_path"`
	SystemPromptText     string
	DatabaseFile         string `yaml:"database_file"`
	BotToken             string `yaml:"bot_token"`
	OpenRouterAiModel    string `yaml:"openrouter_ai_model"`
	LogLevel             string `yaml:"log_level"`
}

func (c *Config) Validate() error {
	if len(c.ApiKeys) == 0 {
		return errors.New("no api_keys specified")
	}
	for _, key := range c.ApiKeys {
		if len(key) < apiKeyLenMin {
			return errors.New("api key is too short")
		}
	}
	if len(c.DatabaseFile) == 0 {
		return errors.New("database file path is empty")
	}
	if len(c.BotToken) == 0 {
		return errors.New("bot token is empty")
	}
	if len(c.SystemPromptText) == 0 {
		return errors.New("system prompt text is empty")
	}
	if c.LogLevel == "" {
		c.LogLevel = "info"
	}

	return nil
}

func LoadConfig() (*Config, error) {
	var yamlFilePath string
	yamlFilePath = os.Getenv("CONFIG_PATH")
	if yamlFilePath == "" {
		log.Println("CONFIG_PATH env variable not set")
		log.Println("Setting default config file path: ./config/config.yaml")
		yamlFilePath = "./config/config.yaml"
	}
	configFile, err := os.Open(yamlFilePath)
	defer configFile.Close()
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(configFile)
	if err != nil {
		return nil, err
	}
	var config Config

	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}

	sysPromptText, err := parseSysPromptFile(config.SystemPromptFilePath)
	if err != nil {
		return nil, err
	}
	config.SystemPromptText = sysPromptText

	return &config, nil
}

func parseSysPromptFile(filePath string) (string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
