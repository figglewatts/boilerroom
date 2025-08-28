package config

import (
	"boilerroom/internal/sdk/platform"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	AppID       int       `yaml:"app_id"`
	Name        string    `yaml:"name"`
	Description string    `yaml:"description"`
	Preview     bool      `yaml:"preview"`
	Branch      string    `yaml:"branch"`
	PreBuildCmd string    `yaml:"pre_build_cmd"`
	Sdk         SdkConfig `yaml:"sdk"`
	Depots      []Depot   `yaml:"depots"`
}

type SdkConfig struct {
	Path     string `yaml:"path"`
	Username string `yaml:"username"`
}

type Depot struct {
	ID             int               `yaml:"id"`
	Description    string            `yaml:"description"`
	IncludeSdk     bool              `yaml:"include_sdk"`
	SdkPlatform    platform.Platform `yaml:"sdk_platform"`
	SdkDestination string            `yaml:"sdk_destination"`
	PreBuildCmd    string            `yaml:"pre_build_cmd"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file at '%s': %w", path, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("loading project config file at '%s': %w", path, err)
	}
	return &cfg, nil
}

func (conf Config) Save(path string) error {
	data, err := yaml.Marshal(conf)
	if err != nil {
		return fmt.Errorf("creating project yaml: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("writing project config file: %w", err)
	}
	return nil
}
