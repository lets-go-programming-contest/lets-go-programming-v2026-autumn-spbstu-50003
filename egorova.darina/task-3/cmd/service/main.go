package main

import (
	"flag"

	"example.com/username/module-name/internal/config"
	"example.com/username/module-name/internal/currency"
)

func main() {
	configPath := flag.String("config", "", "путь к конфигурационному файлу")
	flag.Parse()

	if *configPath == "" {
		panic("не указан путь к конфигурационному файлу (флаг -config)")
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		panic(err)
	}

	currencies, err := currency.LoadFromXML(cfg.InputFile)
	if err != nil {
		panic(err)
	}

	if err := currency.SaveToJSON(cfg.OutputFile, currencies); err != nil {
		panic(err)
	}
}
