package main

import (
	"flag"
)

type Flags struct {
	ConfigPath string
	LogLevel   string
	Port       int
}

func parseFlags() Flags {
	flags := Flags{}

	flag.StringVar(&flags.ConfigPath, "config", "configs/kernel.yaml", "path to kernel.yaml")
	flag.StringVar(&flags.LogLevel, "log-level", "INFO", "DEBUG|INFO|WARN|ERROR")
	flag.IntVar(&flags.Port, "port", 8080, "HTTP server port")

	flag.Parse()

	return flags
}
