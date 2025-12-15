package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"git.assilvestrar.club/lourenco/gopromtui/internal/app"
	"git.assilvestrar.club/lourenco/gopromtui/internal/config"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to configuration file")
	debug := flag.Bool("debug", false, "enable debug mode")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config file: %v\n", err)
		os.Exit(1)
	}

	application, err := app.New(cfg, *debug)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize app: %v\n", err)
		os.Exit(1)
	}

	if err := application.Run(); err != nil {
		log.Fatal(err)
	}
}
