package router

import (
	"net/http"
	"proxy/utils/helper"

	"github.com/go-chi/chi/v5"
)

type AuthProxyRouter struct {
	proxy http.Handler
}

func NewAuthProxyRouter(targetUrl string) Router {
	return &AuthProxyRouter{
		proxy: helper.ProxyToService(targetUrl, "/api/v1/auth", ""),
	}
}

func (ar *AuthProxyRouter) Register(r chi.Router) {
	r.Handle("/api/v1/auth", ar.proxy)
	r.Handle("/api/v1/auth/*", ar.proxy)
}
