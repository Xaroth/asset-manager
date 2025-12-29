package frontend

import (
	"embed"
	_ "embed"
)

//go:embed all:dist
var Assets embed.FS
