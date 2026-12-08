package controllers

import (
	"fmt"
	"goMod/dto"
	"goMod/producer"
	"net/http"
)

func PingHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Println("1. PingHandler called")

    err := producer.SendConfirmationNotif(dto.NotificationDTO{
        To:         "adityasharma736630@gmail.com",
        Subject:    "Welcome to our platform",
        TemplateID: "welcome",
        Params: map[string]any{
            "name":    "Aditya",
            "appName": "TechnoKeshri",
        },
    })

    if err != nil {
        fmt.Println("2. Queue error:", err)
        http.Error(w, "Queue failed", http.StatusInternalServerError)
        return
    }

    fmt.Println("3. Notification added to queue")
    w.Write([]byte("Ping Pong"))
}