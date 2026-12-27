package main

import (
	"embed"
	"log"

	"github.com/JacobEscoto/lazycanvas/internal/services"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := application.New(application.Options{
		Name:        "LazyCanvas",
		Description: "A lightweight desktop client for Canvas LMS",
		Services: []application.Service{
			application.NewService(&services.ConfigService{}),
			application.NewService(&services.CoursesService{}),
			application.NewService(&services.AssignmentsService{}),
			application.NewService(&services.InboxService{}),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "LazyCanvas",
		Width:            1024,
		Height:           768,
		BackgroundColour: application.NewRGB(6, 7, 15),
		URL:              "/",
	})

	err := app.Run()
	if err != nil {
		log.Fatal(err)
	}
}
