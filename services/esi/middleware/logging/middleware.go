package logging

import (
	"net/http"

	"github.com/xaroth/asset-manager/services/assetmanager"
	"github.com/xaroth/lib-esi-go/middleware"
	"github.com/xaroth/lib-esi-go/request"
)

func Middleware(app *assetmanager.Application) middleware.Middleware {
	return func(next http.RoundTripper) http.RoundTripper {
		return middleware.MiddlewareFunc(func(req *http.Request) (*http.Response, error) {
			ctx := req.Context()
			if info, ok := request.GetRequestInfo(ctx); ok {
				app.Logger.Info("ESI request", "method", info.Method, "path", info.Path)
			} else {
				app.Logger.Info("non-ESI request", "url", req.URL.String())
			}
			return next.RoundTrip(req)
		})
	}
}
