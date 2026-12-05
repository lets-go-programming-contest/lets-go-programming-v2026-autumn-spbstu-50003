package main

import (
	"errors"
	"flag"
	"fmt"

	"github.com/winkttt/task-3/internal/cfg"
	"github.com/winkttt/task-3/internal/rates"
	"github.com/winkttt/task-3/internal/writer"
)

const defaultConfigPath = "config.yaml"

var errNoConfigFlag = errors.New("flag -config is not set")

func run(configPath string) error {
	if configPath == "" {
		return errNoConfigFlag
	}

	loadedCfg, err := cfg.Read(configPath)
	if err != nil {
		return fmt.Errorf("read config: %w", err)
	}

	currencies, err := rates.Load(loadedCfg.InputFile)
	if err != nil {
		return fmt.Errorf("load rates: %w", err)
	}

	rates.SortDesc(currencies)

	if err := writer.SaveJSON(loadedCfg.OutputFile, currencies); err != nil {
		return fmt.Errorf("save json: %w", err)
	}

	return nil
}

func main() {
	configPath := flag.String("config", defaultConfigPath, "path to yaml config file")
	flag.Parse()

	if err := run(*configPath); err != nil {
		panic(err)
	}
}
