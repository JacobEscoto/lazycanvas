// Package services exposes LazyCanvas domain operations to the Wails frontend.
package services

import (
	"fmt"

	"github.com/JacobEscoto/lazycanvas/internal/canvas"
	"github.com/JacobEscoto/lazycanvas/internal/config"
)

func loadCanvasClient() (*canvas.Client, error) {
	exists, err := config.HasConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to check configuration: %w", err)
	}
	if !exists {
		return nil, fmt.Errorf("no configuration file found; initialize configuration first")
	}

	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load configuration: %w", err)
	}

	client, err := canvas.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create Canvas client: %w", err)
	}
	return client, nil
}
