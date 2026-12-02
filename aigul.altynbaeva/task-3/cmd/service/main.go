package main

import (
	"task-3/internal/config"
	"task-3/internal/converter"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	conf, err := config.Load()
	must(err)

	must(converter.Process(conf.InputFile, conf.OutputFile))
}
