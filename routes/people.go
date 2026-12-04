package routes

import (
	"go.laravel.com/routing"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/access"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/graphql"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/visitor"
)

func peopleRoutes(route *routing.Router) {
	route.Get("/visitor", visitor.Show)
	route.Get("/access", access.Show)
	route.Get("/graphql-examples", graphql.Show)
}
