package helper

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

func ProxyToService(targetUrl string, stripPrefix string, addPrefix string) http.Handler {
	target, err := url.Parse(targetUrl)
	if err != nil || target.Scheme == "" || target.Host == "" {
		fmt.Println("Error parsing target URL:", targetUrl, err)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			WriteJsonErrResponse(w, http.StatusBadGateway, "Invalid upstream service configuration", err)
		})
	}

	return &httputil.ReverseProxy{
		Rewrite: func(req *httputil.ProxyRequest) {
			req.SetURL(target)
			req.SetXForwarded()

			path := req.In.URL.Path
			if stripPrefix != "" && strings.HasPrefix(path, stripPrefix) {
				path = strings.TrimPrefix(path, stripPrefix)
				if path == "" {
					path = "/"
				}
			}

			if addPrefix != "" {
				if path == "/" {
					path = addPrefix
				} else {
					path = strings.TrimRight(addPrefix, "/") + "/" + strings.TrimLeft(path, "/")
				}
			}

			if target.Path != "" && target.Path != "/" {
				path = strings.TrimRight(target.Path, "/") + "/" + strings.TrimLeft(path, "/")
			}

			req.Out.URL.Path = path
			req.Out.URL.RawPath = ""

			fmt.Println("Proxying request:", req.In.Method, req.In.URL.Path, "->", req.Out.URL.String())
		},

		ErrorHandler: func(
			w http.ResponseWriter,
			r *http.Request,
			err error,
		) {
			fmt.Println("Proxy error:", err)
			WriteJsonErrResponse(w, http.StatusBadGateway, "Failed to fetch from upstream service", err)
		},
	}
}
