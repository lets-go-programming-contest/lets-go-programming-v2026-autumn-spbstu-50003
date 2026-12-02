package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	InputFile  string `yaml:"input-file"`
	OutputFile string `yaml:"output-file"`
}

func Load(path string) (Config, error) {
	cfgBytes, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config file: %w", err)
	}

	var conf Config
	if err := yaml.Unmarshal(cfgBytes, &conf); err != nil {
		return Config{}, fmt.Errorf("unmarshal config yaml: %w", err)
	}

	return conf, nil
}
