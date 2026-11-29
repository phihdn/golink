package api

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/redis/go-redis/v9"
	echoSwagger "github.com/swaggo/echo-swagger/v2"

	"github.com/phihdn/golink/docs"
	"github.com/phihdn/golink/internal/config"
	"github.com/phihdn/golink/internal/handler"
	"github.com/phihdn/golink/internal/repository"
	"github.com/phihdn/golink/internal/service"
	"github.com/phihdn/golink/pkg/random"
	"github.com/phihdn/golink/pkg/validator"
)

// Engine is the interface of engine struct
type Engine interface {
	Start() error
	ServeHTTP(w http.ResponseWriter, req *http.Request)
}

type engine struct {
	app         *echo.Echo
	cfg         *config.Config
	redisClient *redis.Client
}

// NewEngine create API Engine
func NewEngine(cfg *config.Config, redisClient *redis.Client) Engine {
	e := &engine{app: echo.New(), cfg: cfg, redisClient: redisClient}
	e.app.Validator = validator.New()
	e.initRoutes()
	return e
}

// Start starts the HTTP server on the configured port
func (e *engine) Start() error { return e.app.Start(":" + e.cfg.Port) }

func (e *engine) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	e.app.ServeHTTP(w, req)
}

func (e *engine) initRoutes() {
	// khoi tao handler
	healthCheckRepo := repository.NewHealthCheck(e.redisClient)
	healthSvc := service.NewHealth(e.cfg.ServiceName, e.cfg.InstanceID, healthCheckRepo)
	healthHandler := handler.NewHealth(healthSvc)

	randomGen := random.New()
	genPassHandler := handler.NewGenPass(randomGen)

	urlStorageRepo := repository.NewURLStorage(e.redisClient)
	shortenURLSvc := service.NewShortenUrl(urlStorageRepo, randomGen)
	shortenHandler := handler.NewShortenLink(shortenURLSvc)

	// health-check
	e.app.GET("/health-check", healthHandler.Check)

	// swagger: tell it the public host and path prefix, which differ behind a proxy
	docs.SwaggerInfo.Host = e.cfg.Hostname
	docs.SwaggerInfo.BasePath = e.cfg.BasePath
	e.app.GET("/swagger/*", echoSwagger.EchoWrapHandler())

	v1Routes := e.app.Group("/v1")
	{
		v1Routes.GET("/gen-pass", genPassHandler.GeneratePassword)

		// link-related
		v1Routes.POST("/links/shorten", shortenHandler.CreateShortenLink)
		v1Routes.GET("/links/redirect/:code", shortenHandler.Redirect)
	}
}
