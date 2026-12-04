// Package search holds the handler of the cross model search.
package search

import (
	"github.com/ozkanozcan/ozsuite-go/laravelgo/crosssearch"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/blog"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/models"
)

const perPage = 10

// Hit is one search result: the type of its model, a title and a link.
type Hit struct {
	Type    string
	Title   string
	Excerpt string
	URL     string
}

// Page is the data of the search page.
type Page struct {
	blog.Chrome
	Term   string
	Hits   []Hit
	Pager  *pagination.Paginator[crosssearch.Result]
	Counts map[string]int
	SQL    string
}

// Index searches posts (title and body) and categories (name) with one
// crosssearch query and lists the mixed results, each with its type.
func Index(r *web.Request) *web.Response {
	chrome, err := blog.NewChrome(r)
	if err != nil {
		return web.Fail(err)
	}
	term := r.URL.Query().Get("q")
	page := Page{Chrome: chrome, Term: term}
	if term == "" {
		return web.View("search.index", page)
	}

	search := crosssearch.NewSearch().
		Add(model.Query[models.Post](), "title", "body").
		Add(model.Query[models.Category](), "name").
		IgnoreCase(true).
		OrderByRelevance()
	if page.SQL, _, err = search.ToSQL(r, term); err != nil {
		return web.Fail(err)
	}
	if page.Counts, err = search.CountBySource(r, term); err != nil {
		return web.Fail(err)
	}
	pager, err := search.Paginate(r, r.Page(perPage), term)
	if err != nil {
		return web.Fail(err)
	}
	page.Pager = pager.WithQueryString()
	for _, result := range pager.Items() {
		hit, err := hitOf(r, result)
		if err != nil {
			return web.Fail(err)
		}
		page.Hits = append(page.Hits, hit)
	}

	return web.View("search.index", page)
}

func hitOf(r *web.Request, result crosssearch.Result) (Hit, error) {
	if post, ok := crosssearch.As[models.Post](result); ok {
		row, err := blog.Row(r, post)

		return Hit{Type: result.Type, Title: post.Title, Excerpt: post.Locale + " / " + post.Status, URL: row.URL}, err
	}
	category, _ := crosssearch.As[models.Category](result)
	link, err := urls.Route(r, blog.RouteName(r, "posts.index"), "category", category.ID)

	return Hit{Type: result.Type, Title: category.Name, Excerpt: "/" + category.Slug, URL: link}, err
}
