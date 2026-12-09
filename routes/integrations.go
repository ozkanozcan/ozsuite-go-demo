package routes

import (
	"go.laravel.com/routing"

	"github.com/ozkanozcan/ozsuite-go-demo/handlers/notifications"
	"github.com/ozkanozcan/ozsuite-go-demo/handlers/payments"
	"github.com/ozkanozcan/ozsuite-go-demo/handlers/webpush"
)

func integrationsRoutes(route *routing.Router) {
	route.Get("/payments", payments.Show)
	route.Post("/payments", payments.Store)
	route.Get("/notifications", notifications.Show)
	route.Post("/notifications", notifications.Send)
	route.Post("/notifications/mail", notifications.Mail)
	route.Get("/webpush", webpush.Show)
	route.Post("/webpush/subscriptions", webpush.Subscribe)
	route.Delete("/webpush/subscriptions", webpush.Unsubscribe)
	route.Post("/webpush/send", webpush.Send)
}
