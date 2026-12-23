package main

import (
	"flag"
	"fmt"
	"os"

	"ayjan.tegelekova/task-3/internal/config"
	"ayjan.tegelekova/task-3/internal/currency"
	"ayjan.tegelekova/task-3/internal/output"
)

func main() {
	configPath := flag.String("config", "", "path to config file")
	flag.Parse()

	if *configPath == "" {
		_, _ = fmt.Fprintln(os.Stderr, "config path is required")
		os.Exit(1)
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)

		os.Exit(1)
	}

	valutes, err := currency.ReadXML(cfg.InputFile)
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)

		os.Exit(1)
	}

	currency.SortByValueDesc(valutes)

	err = output.SaveJSON(cfg.OutputFile, valutes)
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)

		os.Exit(1)
	}
}
