package router

import (
	"net/http"
	"proxy/middleware"
	"proxy/utils/helper"

	"github.com/go-chi/chi/v5"
)

type HotelProxyRouter struct {
	proxy http.Handler
}

func NewHotelProxyRouter(targetUrl string) Router {
	return &HotelProxyRouter{
		proxy: helper.ProxyToService(targetUrl, "", ""),
	}
}

func (hr *HotelProxyRouter) Register(r chi.Router) {
	// Public read routes
	r.Get("/api/v1/hotels", hr.proxy.ServeHTTP)
	r.Get("/api/v1/hotels/*", hr.proxy.ServeHTTP)
	r.Get("/api/v1/rooms/available", hr.proxy.ServeHTTP)
	r.Get("/api/v1/room-categories", hr.proxy.ServeHTTP)
	r.Get("/api/v1/room-categories/*", hr.proxy.ServeHTTP)

	// Protected routes
	r.Group(func(protected chi.Router) {
		protected.Use(middleware.JWTMiddlewareAuth)

		protected.Post("/api/v1/hotels", hr.proxy.ServeHTTP)
		protected.Delete("/api/v1/hotels/*", hr.proxy.ServeHTTP)

		protected.Post("/api/v1/rooms/*", hr.proxy.ServeHTTP)

		protected.Handle("/api/v1/scheduler", hr.proxy)
		protected.Handle("/api/v1/scheduler/*", hr.proxy)
	})
}
