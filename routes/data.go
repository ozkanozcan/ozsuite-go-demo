package routes

import (
	"go.laravel.com/routing"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/developer"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/excel"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/insights"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/redirects"
)

func dataRoutes(route *routing.Router) {
	route.Get("/insights", insights.Show)
	route.Get("/excel", excel.Show)
	route.Get("/excel/export/{format}", excel.Export)
	route.Post("/excel/import", excel.Import)
	route.Get("/developer", developer.Show)
	route.Get("/admin/redirects", redirects.Show)
	route.Post("/admin/redirects", redirects.Store)
}
