package transport

import (
	"net/http"
	"time"

	defaults "github.com/xaroth/lib-esi-go"
	"github.com/xaroth/lib-esi-go/middleware"
	"github.com/xaroth/lib-esi-go/middleware/authentication"
	"github.com/xaroth/lib-esi-go/middleware/compatibilitydate"
	"github.com/xaroth/lib-esi-go/middleware/timeout"
	"github.com/xaroth/lib-esi-go/middleware/useragent"
)

type transportChain struct {
	base        http.RoundTripper
	middlewares []middleware.Middleware

	timeout time.Duration
}

func (c *transportChain) RoundTrip(req *http.Request) (*http.Response, error) {
	rt := c.base

	// Reverse the middleware chain to ensure that the middleware is applied in the correct order.
	for i := len(c.middlewares) - 1; i >= 0; i-- {
		rt = c.middlewares[i](rt)
	}

	return rt.RoundTrip(req)

}

func NewESITransport(applicationName, applicationVersion string, contact []string, opts ...Option) http.RoundTripper {
	chain := &transportChain{
		base: http.DefaultTransport,
		middlewares: []middleware.Middleware{
			timeout.Middleware,
			useragent.Middleware(applicationName, applicationVersion, contact...),
			compatibilitydate.Middleware,
			authentication.Middleware,
		},
		timeout: defaults.RequestTimeout,
	}

	for _, opt := range opts {
		opt(chain)
	}

	return chain
}
