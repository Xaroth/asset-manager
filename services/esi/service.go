package esi

import (
	"net/http"

	"github.com/xaroth/lib-esi-go/middleware/cache"
	"github.com/xaroth/lib-esi-go/middleware/ratelimiting"
	"github.com/xaroth/lib-esi-go/middleware/ratelimiting/memory"
	"github.com/xaroth/lib-esi-go/transport"

	"github.com/xaroth/asset-manager/services/assetmanager"
	"github.com/xaroth/asset-manager/services/esi/middleware/logging"
)

func NewClient(app *assetmanager.Application) *http.Client {
	ratelimiter := memory.New()
	cacheStorage := cache.NewMemoryStorage(5000)

	return &http.Client{
		Transport: transport.NewESITransport(
			app.Name(),
			app.Version(),
			[]string{"+https://github.com/xaroth/asset-manager", "eve:Xaroth brook"},
			transport.WithMiddlewares(
				logging.Middleware(app),
				ratelimiting.Middleware(ratelimiter),
				cache.Middleware(cacheStorage),
			),
		),
	}
}
