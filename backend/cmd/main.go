package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"thriftify/api"
	"thriftify/config"
	"thriftify/modules"
)

func main() {

	appCtx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("failed to load application config. exited")
		return
	}

	appModules, err := modules.New(appCtx, cfg)
	if err != nil {
		log.Fatalf("error initialising modules: %s", err.Error())
		return
	}

	api := api.New(cfg, appModules)

	go api.Start()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan
}
