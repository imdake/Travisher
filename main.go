package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIcon []byte // 关于对话框和系统窗口使用的应用图标

func main() {
	setDisplayName("Travisher")
	svc := NewAppService()
	app := application.New(application.Options{
		Name:        "Travisher",
		Description: "本地音视频处理",
		Icon:        appIcon,
		Services: []application.Service{
			application.NewService(svc),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:              "Travisher",
		Width:              1100,
		Height:             720,
		MinWidth:           920,
		MinHeight:          600,
		EnableFileDrop:     true,
		UseApplicationMenu: true,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 48,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(247, 248, 249),
		URL:              "/",
	})

	win.OnWindowEvent(events.Common.WindowFilesDropped, func(event *application.WindowEvent) {
		app.Event.Emit("files-dropped", event.Context().DroppedFiles())
	})

	win.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		if svc.HasActiveJobs() && !svc.AllowClose() {
			event.Cancel()
			app.Event.Emit("ask-close", true)
		}
	})

	svc.applyMenu()
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(event *application.ApplicationEvent) {
		svc.applyMenu()
	})

	app.Event.OnApplicationEvent(events.Mac.ApplicationShouldHandleReopen, func(event *application.ApplicationEvent) {
		for _, w := range app.Window.GetAll() {
			w.UnMinimise()
			if !w.IsVisible() {
				w.Show()
			}
		}
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
