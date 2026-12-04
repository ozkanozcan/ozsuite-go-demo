package routes

import (
	"github.com/ozkanozcan/ozsuite-go/laravelgo/localization"
	"go.laravel.com/routing"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/categories"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/posts"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/search"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/ozsuite"
)

// blogRoutes registers the blog once per locale: /posts for the hidden default
// locale (en), /tr/posts, and the /en/posts copy that the localization package
// registers next to it. No RedirectFilter is used, so all three answer 200.
func blogRoutes(route *routing.Router) {
	ozsuite.BlogLocalization().Routes(route, func(g *localization.Group) {
		g.Get("/posts", posts.Index).Name("posts.index")
		g.Get("/posts/categories", categories.Index).Name("posts.categories")
		g.Get("/posts/search", search.Index).Name("posts.search")
		g.Get("/posts/new", posts.Create).Name("posts.create")
		g.Post("/posts", posts.Store).Name("posts.store")
		g.Post("/posts/cache/flush", posts.FlushCache).Name("posts.flush")
		g.Get("/posts/{post}/edit", posts.Edit).Name("posts.edit")
		g.Put("/posts/{post}", posts.Update).Name("posts.update")
		g.Get("/posts/{post}/{slug?}", posts.Show).Name("posts.show")
	})
}
