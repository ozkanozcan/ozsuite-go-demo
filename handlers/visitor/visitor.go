package visitor

import "go.laravel.com/web"

func Show(r *web.Request) *web.Response {
	return web.View("visitor", nil)
}
