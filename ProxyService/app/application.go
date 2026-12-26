package app

import (
	"fmt"
	"net/http"
	"net/netip"
	"proxy/config"
	"proxy/middleware"
	ratelimit "proxy/ratelimiter"
	"proxy/router"
	"time"
)

type Config struct {
	Addr                   string
	AuthServiceURL         string
	HotelServiceURL        string
	BookingServiceURL      string
	NotificationServiceURL string
	ReviewServiceURL       string
}

type Application struct {
	Config Config
}

func NewApplication(c Config) *Application {
	return &Application{
		Config: c,
	}
}

func NewConfig() Config {
	return Config{
		Addr:                   config.GetString("PORT", ":8081"),
		AuthServiceURL:         config.GetString("AUTH_SERVICE_URL", "http://localhost:8080"),
		HotelServiceURL:        config.GetString("HOTEL_SERVICE_URL", "http://localhost:3000"),
		BookingServiceURL:      config.GetString("BOOKING_SERVICE_URL", "http://localhost:3001"),
		NotificationServiceURL: config.GetString("NOTIFICATION_SERVICE_URL", "http://localhost:3003"),
		ReviewServiceURL:       config.GetString("REVIEW_SERVICE_URL", "http://localhost:3007"),
	}
}

func (app *Application) Run() error {
	authRouter := router.NewAuthProxyRouter(app.Config.AuthServiceURL)
	hotelRouter := router.NewHotelProxyRouter(app.Config.HotelServiceURL)
	bookingRouter := router.NewBookingProxyRouter(app.Config.BookingServiceURL)
	notificationRouter := router.NewNotificationProxyRouter(app.Config.NotificationServiceURL)
	reviewRouter := router.NewReviewProxyRouter(app.Config.ReviewServiceURL)

	limiter, err := ratelimit.NewTokenBucket(5, 20)
	if err != nil {
		return fmt.Errorf("failed to initialize rate limiter: %w", err)
	}
	defer limiter.Close()

	rateLimitConfig := middleware.RateLimitConfig{
		TrustedProxies: []netip.Prefix{},
	}

	chiRouter, err := router.SetUpRouter(
		[]router.Router{
			authRouter,
			hotelRouter,
			bookingRouter,
			notificationRouter,
			reviewRouter,
		},
		limiter,
		rateLimitConfig,
	)
	if err != nil {
		return fmt.Errorf("failed to setup router: %w", err)
	}

	server := &http.Server{
		Addr:         app.Config.Addr,
		Handler:      chiRouter,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	fmt.Println("proxy server listening on", app.Config.Addr)
	fmt.Println("  auth         ->", app.Config.AuthServiceURL)
	fmt.Println("  hotel        ->", app.Config.HotelServiceURL)
	fmt.Println("  booking      ->", app.Config.BookingServiceURL)
	fmt.Println("  notification ->", app.Config.NotificationServiceURL)
	fmt.Println("  review       ->", app.Config.ReviewServiceURL)

	return server.ListenAndServe()
}
