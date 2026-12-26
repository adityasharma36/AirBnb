package controllers

import (
	"net/http"
	"proxy/utils/helper"
)

func PingHandler(w http.ResponseWriter, r *http.Request) {
	helper.WriteJsonSucResp(w, http.StatusOK, "Proxy service is running", map[string]string{
		"status": "ok",
	})
}
