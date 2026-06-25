package main

import (
	"log"
	"thriftify/config"
	"thriftify/modules"
)

func main() {

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("failed to load application config. exited")
	}

	_, err = modules.New(cfg)
	if err != nil {
		log.Fatalf("error initialising modules: %s", err.Error())
	}
}
