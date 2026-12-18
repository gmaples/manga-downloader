// Copyright (C) 2023-2026 Òscar Casajuana Alonso

//go:build !android && !bridgedev

package main

import (
	_ "embed"
	"log"

	"github.com/elboletaire/manga-downloader/browser"
	"github.com/wailsapp/wails/v3/pkg/application"
	wailsevents "github.com/wailsapp/wails/v3/pkg/events"
)

// appIcon is the window icon on Linux. It's the free-shape mark rather than
// the macOS tile, which would look like a box on a Linux taskbar. Windows and
// macOS take theirs from build/ at packaging time.
//
//go:embed build/linux/icon.png
var appIcon []byte

func main() {
	rt := &wailsRuntime{}
	var app *App
	// notify is called from the download goroutines too, so it reads app
	// through the pointer set before the window opens. Warnings raised while
	// the options load come before that, hence the nil check.
	ctrl, prefsPath := newSession(func() {
		if app != nil {
			app.notify()
		}
	})
	app = newApp(ctrl, rt, prefsPath, Tag, versionString())

	wapp := application.New(application.Options{
		Name:       "Manga Downloader",
		Services:   []application.Service{boundService(app)},
		Assets:     application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		OnShutdown: app.shutdown,
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		Linux: application.LinuxOptions{ProgramName: "manga-downloader-gui"},
	})
	installMenu(wapp)
	window := wapp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Manga Downloader",
		Width:            1100,
		Height:           760,
		MinWidth:         900,
		MinHeight:        600,
		BackgroundColour: startupBackground(),
		URL:              "/",
		Linux:            application.LinuxWindow{Icon: appIcon},
	})
	// set before Run, so the page's first calls find them in place
	app.quit = wapp.Quit
	rt.set(wapp, window)
	wapp.Event.OnApplicationEvent(wailsevents.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		app.start()
	})

	err := wapp.Run()
	// Closing the window on Windows posts a quit message and skips OnShutdown,
	// so shut down here too; shutdown is idempotent
	app.shutdown()
	browser.Close()
	if err != nil {
		log.Fatal(err)
	}
}

// boundService registers the methods of s with the window. Wails takes a bound
// call's error marshaler from the service, not from application.Options.
func boundService[T any](s *T) application.Service {
	return application.NewServiceWithOptions(s, application.ServiceOptions{MarshalError: marshalError})
}
