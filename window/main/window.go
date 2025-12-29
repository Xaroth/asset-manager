package mainwindow

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/xaroth/asset-manager/services/assetmanager"
)

func New(app *assetmanager.Application) *application.WebviewWindow {
	return app.Window.NewWithOptions(application.WebviewWindowOptions{
		URL:             "index.html",
		Title:           "Test",
		Width:           800,
		Height:          800,
		StartState:      application.WindowStateNormal,
		InitialPosition: application.WindowCentered,
	})
}
