package router

import (
	"net/http"
	"proxy/utils/helper"

	"github.com/go-chi/chi/v5"
)

type NotificationProxyRouter struct {
	proxy http.Handler
}

func NewNotificationProxyRouter(targetUrl string) Router {
	return &NotificationProxyRouter{
		proxy: helper.ProxyToService(targetUrl, "/api/v1/notifications", "/api/v1"),
	}
}

func (nr *NotificationProxyRouter) Register(r chi.Router) {
	r.Handle("/api/v1/notifications", nr.proxy)
	r.Handle("/api/v1/notifications/*", nr.proxy)
}
