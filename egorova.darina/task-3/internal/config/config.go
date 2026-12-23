package config

import "os"

// Config описывает содержимое конфигурационного файла.
type Config struct {
	InputFile  string `yaml:"input-file"`
	OutputFile string `yaml:"output-file"`
}

// Load читает конфигурацию по пути path и декодирует YAML.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	cfg := &Config{}
	if err := yamlUnmarshal(data, cfg); err != nil {
		return nil, err
	}

	if cfg.InputFile == "" || cfg.OutputFile == "" {
		return nil, ErrMissingFields
	}

	return cfg, nil
}
