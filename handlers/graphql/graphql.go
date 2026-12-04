package graphql

import "go.laravel.com/web"

func Show(r *web.Request) *web.Response {
	return web.View("graphql", nil)
}
