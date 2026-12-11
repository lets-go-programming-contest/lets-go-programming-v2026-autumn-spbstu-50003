package config

import (
	"flag"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

const defaultConfigPath = "config.yaml"

type Config struct {
	InputFile  string `yaml:"input-file"`
	OutputFile string `yaml:"output-file"`
}

func Load() (Config, error) {
	configPath := flag.String("config", defaultConfigPath, "path to config file")
	flag.Parse()

	cfgBytes, err := os.ReadFile(*configPath)
	if err != nil {
		return Config{}, fmt.Errorf("read config file: %w", err)
	}

	var conf Config
	if err := yaml.Unmarshal(cfgBytes, &conf); err != nil {
		return Config{}, fmt.Errorf("unmarshal config yaml: %w", err)
	}

	return conf, nil
}
