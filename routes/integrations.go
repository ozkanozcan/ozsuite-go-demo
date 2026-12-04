package routes

import (
	"go.laravel.com/routing"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/notifications"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/payments"
)

func integrationsRoutes(route *routing.Router) {
	route.Get("/payments", payments.Show)
	route.Get("/notifications", notifications.Show)
}
