package routes

import (
	"go.laravel.com/routing"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/address"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/calendar"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/codes"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/validation"
)

func formsRoutes(route *routing.Router) {
	route.Get("/address", address.Show)
	route.Get("/validation", validation.Show)
	route.Get("/codes", codes.Show)
	route.Get("/calendar", calendar.Show)
}
