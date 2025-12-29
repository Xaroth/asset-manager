package auth

import "github.com/wailsapp/wails/v3/pkg/application"

func (a *AuthService) NewAuthorizationWindow(authURL string) {
	a.window = a.app.Window.NewWithOptions(application.WebviewWindowOptions{
		URL:             authURL,
		Title:           "EVE SSO Authentication",
		Width:           800,
		Height:          800,
		StartState:      application.WindowStateNormal,
		InitialPosition: application.WindowCentered,
	})
}
