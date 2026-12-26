package router

import (
	"net/http"
	"proxy/middleware"
	"proxy/utils/helper"

	"github.com/go-chi/chi/v5"
)

type BookingProxyRouter struct {
	proxy     http.Handler
	pingProxy http.Handler
}

func NewBookingProxyRouter(targetUrl string) Router {
	return &BookingProxyRouter{
		proxy:     helper.ProxyToService(targetUrl, "", ""),
		pingProxy: helper.ProxyToService(targetUrl, "/api/v1/bookings", "/api/v1"),
	}
}

func (br *BookingProxyRouter) Register(r chi.Router) {
	// Public health/ping routes -> /api/v1/ping... on BookingServices
	r.Get("/api/v1/bookings/ping", br.pingProxy.ServeHTTP)
	r.Get("/api/v1/bookings/ping/*", br.pingProxy.ServeHTTP)

	// Protected booking routes -> /api/v1/booking... on BookingServices
	r.Group(func(protected chi.Router) {
		protected.Use(middleware.JWTMiddlewareAuth)

		protected.Handle("/api/v1/booking", br.proxy)
		protected.Handle("/api/v1/booking/*", br.proxy)
	})
}
