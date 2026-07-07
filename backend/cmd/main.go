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
	"time"
)

func main() {

	appCtx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("failed to load application config: %s", err.Error())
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
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	api.Stop(ctx)
}
