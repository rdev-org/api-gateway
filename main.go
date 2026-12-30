package main

import (
	"fmt"
	"log"

	"github.com/rdev-org/api-gateway/config"
	"github.com/rdev-org/api-gateway/container"
	"github.com/rdev-org/helpers/app"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("[Main] error loading config: %v\n", err)
	}

	c := container.NewContainer()

	addr := fmt.Sprintf("%s:%s", cfg.Host, cfg.Port)
	app.RunApi(addr, c.Routes)
}
