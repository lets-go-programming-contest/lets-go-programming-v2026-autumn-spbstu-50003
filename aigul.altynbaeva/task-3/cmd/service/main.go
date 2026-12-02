package main

import (
	"flag"

	"task-3/internal/config"
	"task-3/internal/converter"
)

const defaultConfigPath = "config.yaml"

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	configPath := flag.String("config", defaultConfigPath, "path to config file")
	flag.Parse()

	conf, err := config.Load(*configPath)
	must(err)

	must(converter.Process(conf.InputFile, conf.OutputFile))

}
