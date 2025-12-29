package assetmanager

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/xaroth/asset-manager/frontend"
)

const (
	AppName     = "asset-manager"
	DisplayName = "Asset Manager"
)

type Application struct {
	*application.App

	localDataPath   string
	roamingDataPath string
	version         string
	name            string
}

func (a *Application) Version() string {
	return a.version
}

func (a *Application) Name() string {
	return a.name
}

func (a *Application) SetVersion(version string) {

}

func New(cfg ...*Config) *Application {
	var config *Config
	if len(cfg) == 0 {
		config = NewConfig()
	} else {
		config = cfg[0]
	}

	app := &Application{
		App: application.New(application.Options{
			Name:        AppName,
			Description: DisplayName,

			Services: []application.Service{},

			Assets: application.AssetOptions{
				Handler: application.BundledAssetFileServer(frontend.Assets),
			},
			Mac: application.MacOptions{
				ApplicationShouldTerminateAfterLastWindowClosed: true,
			},
			Windows: application.WindowsOptions{
				DisableQuitOnLastWindowClosed: false,
				// WebviewUserDataPath is the path where WebView stores its data.
				WebviewUserDataPath: config.RoamingDataPath,
			},
			Linux: application.LinuxOptions{
				DisableQuitOnLastWindowClosed: false,
				ProgramName:                   AppName,
			},
		}),
		localDataPath:   config.LocalDataPath,
		roamingDataPath: config.RoamingDataPath,
		version:         "0.0",
	}
	app.ensurePathsExist()

	return app
}
