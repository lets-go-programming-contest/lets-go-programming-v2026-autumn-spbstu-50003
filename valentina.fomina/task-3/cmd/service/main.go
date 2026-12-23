package main

import (
	"flag"

	"valentina.fomina/task-3/internal/config"
	"valentina.fomina/task-3/internal/currency"
)

func main() {
	cfgPath := flag.String("config", "config.yaml", "path to config file")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		panic(err)
	}

	items, err := currency.ParseXML(cfg.InputFile)
	if err != nil {
		panic(err)
	}

	currency.SortByValueDesc(items)

	if err := currency.SaveJSON(cfg.OutputFile, items); err != nil {
		panic(err)
	}
}
