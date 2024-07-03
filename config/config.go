package config

import (
	"encoding/json"
	"log"
	"os"
)

// swagger: model Config
type Config struct {
	APIEndpoint  string `json:"api_endpoint" `
	Port         string `json:"port" swaggerignore:"true"`
	Username     string `json:"username" swaggerignore:"true"`
	Password     string `json:"password" swaggerignore:"true"`
	CookieName   string `json:"cookie_name" swaggerignore:"true"`
	CookieValue  string `json:"cookie_value" swaggerignore:"true"`
	CookieMaxAge int    `json:"cookie_max_age" swaggerignore:"true"`
	CookiePath   string `json:"cookie_path" swaggerignore:"true"`
}

func LoadConfig(filePath string) (*Config, error) {
	log.Println("OPening the config.json file... ")
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	// Defer is used for purposes of cleanup like
	// closing a running file after the file has
	// been written and main //function has
	// completed execution
	defer file.Close()

	var config Config
	log.Println("Decoding the config.json file... ")
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

func SaveConfig(filePath string, config *Config) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	return encoder.Encode(config)
}
