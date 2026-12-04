package posts

import "go.laravel.com/web"

func Show(r *web.Request) *web.Response {
	return web.View("posts.index", nil)
}
