package ozsuite

import (
	laravel "go.laravel.com"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/breadcrumbs"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/columnsortable"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/crosssearch"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/hashids"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/localization"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/modelfilter"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/nestedset"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/querycache"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/revisionable"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/slug"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/blog"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/models"
)

// blogLocalization is shared with routes/blog.go, which registers the blog
// routes once per locale through it.
var blogLocalization = localization.New(func(c *localization.Config) {
	c.Locales, _ = localization.Pick("en", "tr")
	c.DefaultLocale = "en"
	// The default locale has no prefix, so /posts answers as English. Its
	// /en/posts copy is registered too and no RedirectFilter is added, so
	// /posts, /en/posts and /tr/posts all answer 200.
	c.HideDefaultLocaleInURL = true
	c.UseAcceptLanguageHeader = false
})

// BlogLocalization returns the localization package that routes/blog.go
// registers the blog routes with.
func BlogLocalization() *localization.Package { return blogLocalization }

// blogPackages returns the packages of the Blog pages, configured for the demo.
func blogPackages(d *Demo) []laravel.Package {
	return []laravel.Package{
		slug.New(func(c *slug.Config) { c.Locale = slug.LocaleTurkish }),
		hashids.New(func(c *hashids.Config) {
			if c.Salt == "" {
				c.Salt = "ozsuite go demo"
			}
			if c.Length == 0 {
				c.Length = 6
			}
		}),
		columnsortable.New(),
		modelfilter.New(),
		blog.NewCache(),
		querycache.New(
			querycache.Configure(func(c *querycache.Config) { c.Store = blog.StoreName }),
			querycache.Observe[models.Post](),
			querycache.Observe[models.Category](),
		),
		revisionable.New(revisionable.Track[models.Post]()),
		crosssearch.New(func(c *crosssearch.Config) {
			c.IgnoreCase = true
			// Match inside words: "go" finds "Hello from Laravel Go".
			c.BeginWildcard = true
		}),
		nestedset.New(),
		blogLocalization,
	}
}

// blogGroups are the route name prefixes of the localized blog routes, with
// the locale each serves: /posts, /tr/posts and the /en/posts copy of the
// hidden default locale.
var blogGroups = []struct{ prefix, locale string }{
	{"en.", "en"}, {"tr.", "tr"}, {"redirect.en.", "en"},
}

// blogCrumbs defines the breadcrumbs of the Blog routes below the page
// trails that crumbs.go defines. Each trail is named like its route, in each
// locale group, so the breadcrumbs package finds it by the route's name.
func blogCrumbs(r *breadcrumbs.Registry) error {
	for _, g := range blogGroups {
		l := blog.LabelsFor(g.locale)
		root := func(b *breadcrumbs.Builder) *breadcrumbs.Builder {
			b.Push(l.Home, "/")

			return breadcrumbs.PushRoute(b, l.Blog, g.prefix+"posts.index")
		}
		trails := map[string]breadcrumbs.Definition{
			"posts.index":      func(b *breadcrumbs.Builder, _ breadcrumbs.Params) { b.Push(l.Home, "/").PushTitle(l.Blog) },
			"posts.categories": func(b *breadcrumbs.Builder, _ breadcrumbs.Params) { root(b).PushTitle(l.Categories) },
			"posts.search":     func(b *breadcrumbs.Builder, _ breadcrumbs.Params) { root(b).PushTitle(l.Search) },
			"posts.create":     func(b *breadcrumbs.Builder, _ breadcrumbs.Params) { root(b).PushTitle(l.NewPost) },
			"posts.show":       func(b *breadcrumbs.Builder, p breadcrumbs.Params) { postTrail(root(b), g.prefix, p, "") },
			"posts.edit":       func(b *breadcrumbs.Builder, p breadcrumbs.Params) { postTrail(root(b), g.prefix, p, l.EditPost) },
		}
		for key, def := range trails {
			if err := r.Define(g.prefix+key, def); err != nil {
				return err
			}
		}
	}

	return nil
}

// postTrail adds the category path of a post and the post itself to a trail:
// Home / Blog / Engineering / Go / Post. The post comes from the hashid in the
// route's parameters and the categories from the nested set. A post that does
// not exist leaves the trail at the blog; its handler answers 404.
func postTrail(b *breadcrumbs.Builder, prefix string, p breadcrumbs.Params, suffix string) {
	ctx := b.Context()
	raw, _ := p.String("post")
	id, err := hashids.From(ctx).DecodeOne(raw)
	if err != nil {
		return
	}
	post, err := model.Find[models.Post](ctx, int64(id))
	if err != nil {
		return
	}
	path, err := blog.CategoryPath(ctx, post.CategoryID)
	if err != nil {
		return
	}
	for _, c := range path {
		url, err := urls.Route(ctx, prefix+"posts.index", "category", c.ID)
		b.PushURL(c.Name, url, err)
	}
	if suffix == "" {
		b.PushTitle(post.Title)

		return
	}
	url, err := urls.Route(ctx, prefix+"posts.show", "post", raw, "slug", post.Slug)
	b.PushURL(post.Title, url, err).PushTitle(suffix)
}
