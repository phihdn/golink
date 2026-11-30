package main

import (
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/phihdn/golink/internal/api"
	"github.com/phihdn/golink/internal/config"
	"github.com/phihdn/golink/pkg/logger"
	"github.com/phihdn/golink/pkg/redis"
)

//	@title			golink API
//	@version		1.0
//	@description	URL shortener service.
//	@BasePath		/

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	appLogger, err := logger.New(os.Stderr)
	if err != nil {
		panic(err)
	}
	// Every log line names the service and instance it came from.
	log.Logger = appLogger.With().
		Str("service_name", cfg.ServiceName).
		Str("instance_id", cfg.InstanceID).
		Logger()
	// Handlers log through zerolog.Ctx(request context). Without a logger in
	// the context, fall back to the global one set above.
	zerolog.DefaultContextLogger = &log.Logger

	redisClient, err := redis.NewClient("")
	if err != nil {
		panic(err)
	}

	app := api.NewEngine(&cfg, redisClient)
	err = app.Start()
	if err != nil {
		panic(err)
	}
}
