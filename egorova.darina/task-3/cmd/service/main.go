package main

import (
	"flag"

	"example.com/egorova.darina/task-3/internal/config"
	"example.com/egorova.darina/task-3/internal/currency"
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
