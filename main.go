package main

import (
	"embed"
	"log"

	"github.com/JacobEscoto/lazycanvas/internal/canvas"
	"github.com/JacobEscoto/lazycanvas/internal/services"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	modulesService := &services.ModulesService{}
	exportService := &services.ExportService{}

	app := application.New(application.Options{
		Name:        "LazyCanvas",
		Description: "A lightweight desktop client for Canvas LMS",
		Services: []application.Service{
			application.NewService(&services.ConfigService{}),
			application.NewService(&services.CoursesService{}),
			application.NewService(&services.AssignmentsService{}),
			application.NewService(&services.InboxService{}),
			application.NewService(modulesService),
			application.NewService(&services.CacheService{}),
			application.NewService(exportService),
			application.NewService(&services.CalendarService{}),
			application.NewService(&services.UpdateService{}),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	modulesService.OnProgress = func(p canvas.DownloadProgress) {
		app.Event.Emit("modules:download-progress", p)
	}

	modulesService.SelectDir = func() (string, error) {
		dialog := app.Dialog.OpenFile()
		dialog.SetTitle("Select download folder")
		dialog.CanChooseDirectories(true)
		dialog.CanChooseFiles(false)
		dialog.CanCreateDirectories(true)

		return dialog.PromptForSingleSelection()
	}

	exportService.SelectSaveFile = func(defaultFilename string) (string, error) {
		dialog := app.Dialog.SaveFile()
		dialog.SetMessage("Export course grades")
		dialog.SetFilename(defaultFilename)
		dialog.AddFilter("Excel Workbook (*.xlsx)", "*.xlsx")
		dialog.CanCreateDirectories(true)

		return dialog.PromptForSingleSelection()
	}

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "LazyCanvas",
		Width:            1024,
		Height:           768,
		MinWidth:         768,
		MinHeight:        540,
		BackgroundColour: application.NewRGB(6, 7, 15),
		URL:              "/",
	})

	err := app.Run()
	if err != nil {
		log.Fatal(err)
	}
}
