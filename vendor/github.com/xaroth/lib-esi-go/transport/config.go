package transport

import (
	"net/http"
	"time"

	"github.com/xaroth/lib-esi-go/middleware"
)

type Option func(*transportChain)

func WithTransport(transport http.RoundTripper) Option {
	return func(c *transportChain) {
		c.base = transport
	}
}

func WithMiddleware(middleware middleware.Middleware) Option {
	return func(c *transportChain) {
		c.middlewares = append(c.middlewares, middleware)
	}
}

func WithMiddlewares(middlewares ...middleware.Middleware) Option {
	return func(c *transportChain) {
		c.middlewares = append(c.middlewares, middlewares...)
	}
}

func WithTimeout(timeout time.Duration) Option {
	return func(c *transportChain) {
		c.timeout = timeout
	}
}
