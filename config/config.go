package config

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"

	"github.com/yourusername/JWTAuthenticationService/models"
)

func LoadConfig() (*models.Config, error) {
	// Load the configuration file
	configFile, err := os.Open("config.json")
	if err != nil {
		return nil, err
	}
	defer configFile.Close()

	// Read the configuration file
	configBytes, err := ioutil.ReadAll(configFile)
	if err != nil {
		return nil, err
	}

	// Unmarshal the configuration JSON
	var cfg models.Config
	err = json.Unmarshal(configBytes, &cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}