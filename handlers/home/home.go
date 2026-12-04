package home

import (
	"go.laravel.com/web"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/ozsuite"
)

type page struct {
	Packages []ozsuite.Package
	Groups   []ozsuite.Group
}

func Show(r *web.Request) *web.Response {
	return web.View("home", page{Packages: ozsuite.Catalog, Groups: ozsuite.Groups()})
}
