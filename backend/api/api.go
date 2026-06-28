package api

import (
	"context"
	"log"
	"thriftify/api/httpRouter"
	"thriftify/config"
	"thriftify/modules"
)

type Api struct {
	modules    *modules.Modules
	httpRouter *httpRouter.HttpRouter
}

func New(cfg *config.Config, modules *modules.Modules) *Api {
	httpRouter := httpRouter.New(cfg.HTTPConfig, modules)

	return &Api{
		modules,
		httpRouter,
	}
}

func (a *Api) Start() error {
	err := a.httpRouter.Start()
	log.Println(err)
	return nil
}

func (a *Api) Stop(ctx context.Context) {
	a.httpRouter.Stop(ctx)
}
