package config

import (
	"errors"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// ErrMissingFields возвращается, если в конфиге нет обязательных полей.
var ErrMissingFields = errors.New("config: input-file or output-file is missing")

// Config описывает содержимое конфигурационного файла.
type Config struct {
	InputFile  string `yaml:"input-file"`
	OutputFile string `yaml:"output-file"`
}

// Load читает конфигурацию по пути path и декодирует YAML.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	cfg := &Config{
		InputFile:  "",
		OutputFile: "",
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config yaml: %w", err)
	}

	if cfg.InputFile == "" || cfg.OutputFile == "" {
		return nil, ErrMissingFields
	}

	return cfg, nil
}
