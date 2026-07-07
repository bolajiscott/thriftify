package httpRouter

import (
	"context"
	"fmt"
	"net/http"
	"thriftify/config"
	"thriftify/modules"

	"github.com/gin-gonic/gin"
)

type HttpRouter struct {
	cfg     *config.Config
	port    int64
	modules *modules.Modules
	router  http.Server

	ginRouter *gin.Engine
}

func New(cfg *config.Config, modules *modules.Modules) *HttpRouter {
	router := &HttpRouter{
		cfg:     cfg,
		port:    cfg.HTTPConfig.Port,
		modules: modules,
	}
	return router
}

func (r *HttpRouter) Start() error {
	app := gin.Default()

	r.setupRoutes(app)
	r.setupGlobalRoutes(app)

	r.router.Addr = fmt.Sprintf(":%d", r.port)
	r.router.Handler = app

	return r.router.ListenAndServe()
}

func (r *HttpRouter) Stop(ctx context.Context) {
	r.router.Shutdown(ctx)
}

func (r *HttpRouter) setupRoutes(app *gin.Engine) {
	api := app.Group("/api/v1")

	newUserHandler(r.cfg, r.modules.Users).Setup(api)
	newGroupHandler(r.cfg, r.modules.Group).Setup(api)
}

func (r *HttpRouter) setupGlobalRoutes(app *gin.Engine) {
	app.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(200, "health ok")
	})
}
