package routes

import (
	"go.laravel.com/routing"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/posts"
)

func blogRoutes(route *routing.Router) {
	route.Get("/posts", posts.Show)
}
