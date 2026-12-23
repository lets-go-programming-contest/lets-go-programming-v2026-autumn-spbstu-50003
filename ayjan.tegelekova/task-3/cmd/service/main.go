package main

import (
	"fmt"
	"os"

	"ayjan.tegelekova/task-3/internal/config"
	"ayjan.tegelekova/task-3/internal/currency"
	"ayjan.tegelekova/task-3/internal/output"
)

func main() {
	configPath := "config.yaml"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}

	cfg, err := config.Load(configPath)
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
