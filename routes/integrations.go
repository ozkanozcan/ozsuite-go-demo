package routes

import (
	"go.laravel.com/routing"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/notifications"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/payments"
)

func integrationsRoutes(route *routing.Router) {
	route.Get("/payments", payments.Show)
	route.Post("/payments", payments.Store)
	route.Get("/notifications", notifications.Show)
	route.Post("/notifications", notifications.Send)
	route.Post("/notifications/mail", notifications.Mail)
}
