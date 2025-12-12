package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"git.assilvestrar.club/lourenco/gopromtui/app"
	"git.assilvestrar.club/lourenco/gopromtui/config"
)

func main() {
	conigPath := flag.String("config", "config.yaml", "path to configuration file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config file: %v\n", err)
		os.Exit(1)
	}

	application, err := app.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize app: %v\n", err)
		os.Exit(1)
	}

	if err := application.Run(); err != nil {
		log.Fatal(err)
	}
}
