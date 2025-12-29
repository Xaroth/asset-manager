package assetmanager

import (
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// %LocalAppData$/${DisplayName}
var DefaultLocalDataPath = filepath.Join(application.Path(application.PathConfigHome), DisplayName)

// %RoamingAppData$/${AppName}
var DefaultRoamingpDataPath = filepath.Join(application.Paths(application.PathsDataDirs)[0], DisplayName)

func (a *Application) LocalDataPath(pathParts ...string) string {
	parts := []string{a.localDataPath}
	parts = append(parts, pathParts...)

	return filepath.Join(parts...)
}

func (a *Application) RoamingDataPath(pathParts ...string) string {
	parts := []string{a.roamingDataPath}
	parts = append(parts, pathParts...)

	return filepath.Join(parts...)
}

func (a *Application) ensurePathsExist() {
	os.MkdirAll(a.LocalDataPath(), 0755)
	os.MkdirAll(a.roamingDataPath, 0755)
}
