package config

import (
	"errors"
	"os"

	"gopkg.in/yaml.v3"
)

// ErrMissingFields возвращается, если в конфиге нет обязательных полей.
var ErrMissingFields = errors.New("config: missing input-file or output-file")

type Config struct {
	InputFile  string `yaml:"input-file"`
	OutputFile string `yaml:"output-file"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	if cfg.InputFile == "" || cfg.OutputFile == "" {
		return nil, ErrMissingFields
	}

	return cfg, nil
}
