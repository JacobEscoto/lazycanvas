package main

import (
	"context"
	"embed"
	"log"
	"sync/atomic"
	"time"

	"github.com/JacobEscoto/lazycanvas/internal/canvas"
	"github.com/JacobEscoto/lazycanvas/internal/services"
	"github.com/JacobEscoto/lazycanvas/internal/watcher"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var trayIcon []byte

func main() {
	configService := &services.ConfigService{}
	modulesService := &services.ModulesService{}
	exportService := &services.ExportService{}
	updateService := &services.UpdateService{}

	var minimizeToTray atomic.Bool
	minimizeToTray.Store(configService.GetMinimizeToTray())

	configService.OnMinimizeToTrayChange = func(enabled bool) {
		minimizeToTray.Store(enabled)
	}

	app := application.New(application.Options{
		Name:        "LazyCanvas",
		Description: "A lightweight desktop client for Canvas LMS",
		Services: []application.Service{
			application.NewService(configService),
			application.NewService(&services.CoursesService{}),
			application.NewService(&services.AssignmentsService{}),
			application.NewService(&services.InboxService{}),
			application.NewService(modulesService),
			application.NewService(&services.CacheService{}),
			application.NewService(exportService),
			application.NewService(&services.CalendarService{}),
			application.NewService(updateService),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
	})

	modulesService.OnProgress = func(p canvas.DownloadProgress) {
		app.Event.Emit("modules:download-progress", p)
	}
	updateService.OnProgress = func(p services.UpdateProgress) {
		app.Event.Emit("updater:download-progress", p)
	}

	updateService.OnQuit = func() {
		app.Quit()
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

	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "LazyCanvas",
		Width:            1200,
		Height:           720,
		MinWidth:         960,
		MinHeight:        600,
		StartState:       application.WindowStateMaximised,
		BackgroundColour: application.NewRGB(10, 10, 10),
		URL:              "/",
	})

	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if minimizeToTray.Load() {
			window.Hide()
			e.Cancel()
		}
	})

	watchCtx, cancelWatch := context.WithCancel(context.Background())
	defer cancelWatch()

	watcher := watcher.NewWatcher(
		services.LoadCanvasClient,
		time.Duration(configService.GetPollingInterval())*time.Minute,
	)

	_ = setupSystemTray(app, window, trayIcon, func() {
		go watcher.CheckNow(watchCtx)
	})

	watcher.OnUpdated = func(kind string) {
		app.Event.Emit("canvas:data-updated", kind)
	}
	configService.OnPollingIntervalChange = func(minutes int) {
		watcher.SetInterval(time.Duration(minutes) * time.Minute)
	}
	go watcher.Start(watchCtx)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

func setupSystemTray(
	app *application.App,
	window *application.WebviewWindow,
	icon []byte,
	onRefresh func(),
) *application.SystemTray {
	tray := app.SystemTray.New()

	if len(icon) > 0 {
		tray.SetIcon(icon)
	}

	tray.SetTooltip("LazyCanvas")

	showWindow := func() {
		window.Show()
		window.Focus()
	}

	navigateTo := func(view string) {
		showWindow()
		app.Event.Emit("ui:navigate", view)
	}

	menu := app.NewMenu()

	menu.Add("Show LazyCanvas").OnClick(func(ctx *application.Context) {
		showWindow()
	})

	menu.Add("Hide to Tray").OnClick(func(ctx *application.Context) {
		window.Hide()
	})

	menu.AddSeparator()

	menu.Add("Inbox").OnClick(func(ctx *application.Context) {
		navigateTo("inbox")
	})

	menu.Add("Refresh now").OnClick(func(ctx *application.Context) {
		if onRefresh != nil {
			onRefresh()
		}
	})

	menu.AddSeparator()

	menu.Add("Quit").OnClick(func(ctx *application.Context) {
		app.Quit()
	})

	tray.SetMenu(menu)

	tray.OnClick(func() {
		if window.IsVisible() {
			window.Hide()
		} else {
			showWindow()
		}
	})

	return tray
}
