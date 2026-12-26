package router

import (
	"net/http"
	"proxy/middleware"
	"proxy/utils/helper"

	"github.com/go-chi/chi/v5"
)

type ReviewProxyRouter struct {
	proxy http.Handler
}

func NewReviewProxyRouter(targetUrl string) Router {
	return &ReviewProxyRouter{
		proxy: helper.ProxyToService(targetUrl, "/api/v1", ""),
	}
}

func (rr *ReviewProxyRouter) Register(r chi.Router) {
	// Public read routes -> /reviews... on ReviewService
	r.Get("/api/v1/reviews", rr.proxy.ServeHTTP)
	r.Get("/api/v1/reviews/*", rr.proxy.ServeHTTP)

	// Protected write routes -> /reviews... on ReviewService
	r.Group(func(protected chi.Router) {
		protected.Use(middleware.JWTMiddlewareAuth)

		protected.Post("/api/v1/reviews", rr.proxy.ServeHTTP)
		protected.Put("/api/v1/reviews/*", rr.proxy.ServeHTTP)
		protected.Delete("/api/v1/reviews/*", rr.proxy.ServeHTTP)
	})
}
