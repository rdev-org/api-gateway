package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"github.com/rdev-org/api-gateway/config"
	"github.com/rdev-org/api-gateway/container"
	"github.com/rdev-org/helpers/app"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("[Main] error loading config: %v\n", err)
	}

	ctx := context.Background()

	c := container.MustNewContainer(ctx, cfg)

	addr := net.JoinHostPort(c.Host, c.Port)
	err = app.RunApi(addr, c.Routes, app.Options{
		OnShutdown: func(context.Context) error {
			if err := c.Close(); err != nil {
				return fmt.Errorf("close container: %w", err)
			}
			return nil
		},
	})
	if err != nil {
		log.Fatalf("API gateway exited with error: %v", err)
	}
}
