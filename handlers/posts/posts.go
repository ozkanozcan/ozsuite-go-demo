// Package posts holds the handlers of the blog: the filtered, sortable and
// cached index, the post page with its revisions, and a small editor.
package posts

import (
	"net/http"
	"net/url"
	"strconv"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/columnsortable"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/hashids"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/modelfilter"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/nestedset"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/querycache"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/revisionable"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/blog"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/models"
)

const perPage = 8

// sorter says which columns a request may sort the posts by.
var sorter = columnsortable.Sorter[models.Post]{
	Spec:    columnsortable.NewSpec("posts").Sortable("id", "title", "status", "locale", "views", "published_at"),
	Default: &columnsortable.DefaultSort{Column: "id", Direction: columnsortable.Desc},
}

// Filters are the filters of the index as the form shows them.
type Filters struct {
	Status, Locale, Category, Title string
}

// IndexPage is the data of the posts index.
type IndexPage struct {
	blog.Chrome
	Posts      []blog.PostRow
	Pager      *pagination.Paginator[models.Post]
	Filters    Filters
	Categories []blog.Option
	Statuses   []string
	SQL        string
	Cache      CacheInfo
}

// CacheInfo says what the query cache did for the page.
type CacheInfo struct {
	Hit    bool
	Totals blog.Totals
}

// Index lists posts. The query string filters them (modelfilter), sorts them
// (columnsortable) and the page of results goes through querycache.
func Index(r *web.Request) *web.Response {
	chrome, err := blog.NewChrome(r)
	if err != nil {
		return web.Fail(err)
	}
	filters := filtersOf(r)
	ids, err := categoryIDs(r, filters.Category)
	if err != nil {
		return web.Fail(err)
	}

	filtered := modelfilter.Using(models.PostFilter(ids), modelfilter.InputFromValues(filters.values()))
	sorted, err := sorter.Apply(r, filtered.Query)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	// The id keeps the pages stable when the sort column has ties or the
	// request asked for a column that is not sortable.
	sorted = sorted.OrderByDesc("id")
	sql, _, err := sorted.ToSQL(r)
	if err != nil {
		return web.Fail(err)
	}

	store := blog.CacheOf(r)
	ctx, probe := store.Track(r)
	pager, err := querycache.From(sorted).CacheFor(querycache.Minutes(5)).Paginate(ctx, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	rows, err := blog.Rows(r, pager.Items())
	if err != nil {
		return web.Fail(err)
	}
	options, err := blog.CategoryOptions(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("posts.index", IndexPage{
		Chrome: chrome, Posts: rows, Pager: pager.WithQueryString(), Filters: filters,
		Categories: options, Statuses: models.PostStatuses, SQL: sql,
		Cache: CacheInfo{Hit: probe.Hit(), Totals: store.Totals()},
	})
}

// filtersOf reads the filters of the query string. Under a locale prefix the
// locale filter defaults to the language of the URL, and "all" lifts it.
func filtersOf(r *web.Request) Filters {
	q := r.URL.Query()
	f := Filters{Status: q.Get("status"), Category: q.Get("category"), Title: q.Get("title"), Locale: q.Get("locale")}
	if f.Locale == "" {
		f.Locale = "all"
		if blog.Prefixed(r) {
			f.Locale = blog.Locale(r)
		}
	}

	return f
}

// values returns the input of the model filter; empty values are dropped by
// the filter itself.
func (f Filters) values() url.Values {
	locale := f.Locale
	if locale == "all" {
		locale = ""
	}

	return url.Values{
		"status": {f.Status}, "locale": {locale}, "category": {f.Category}, "title": {f.Title},
	}
}

// categoryIDs returns the chosen category and all of its descendants, which
// the nested set bounds give in one query. An unknown category matches nothing.
func categoryIDs(r *web.Request, raw string) ([]int64, error) {
	if raw == "" {
		return nil, nil
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return []int64{}, nil
	}
	category, err := model.Find[models.Category](r, id)
	if db.IsNotFound(err) {
		return []int64{}, nil
	}
	if err != nil {
		return nil, err
	}
	subtree, err := nestedset.DescendantsAndSelf(r, &category)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(subtree))
	for _, c := range subtree {
		ids = append(ids, c.ID)
	}

	return ids, nil
}

// FlushCache empties the query cache of posts and categories.
func FlushCache(r *web.Request) *web.Response {
	if _, err := querycache.FlushModel(r, models.Post{}); err != nil {
		return web.Fail(err)
	}
	if _, err := querycache.FlushModel(r, models.Category{}); err != nil {
		return web.Fail(err)
	}
	url, err := blog.URL(r, "posts.index")
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(url).With("status", "The query cache was flushed.")
}

// revisionRow is one change of a post as the page shows it.
type revisionRow struct {
	Field, Old, New, Who string
	At                   string
}

// revisionsOf loads the history of a post, newest first.
func revisionsOf(r *web.Request, post models.Post, guest string) ([]revisionRow, error) {
	history, err := revisionable.History(post).OrderByDesc("id").Get(r)
	if err != nil {
		return nil, err
	}
	rows := make([]revisionRow, 0, len(history))
	for _, rev := range history {
		who := guest
		user, err := revisionable.UserResponsible[models.User](r, rev)
		if err != nil {
			return nil, err
		}
		if user != nil {
			who = user.Name
		}
		rows = append(rows, revisionRow{
			Field: revisionable.FieldName[models.Post](rev),
			Old:   text(revisionable.OldValue[models.Post](r, rev)),
			New:   text(revisionable.NewValue[models.Post](r, rev)),
			Who:   who,
			At:    rev.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return rows, nil
}

func text(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

// postFromRoute decodes the hashid of the route and loads the post. A plain
// number or a tampered id is a 404.
func postFromRoute(r *web.Request) (models.Post, error) {
	id, err := hashids.RouteID(r, "post")
	if err != nil {
		return models.Post{}, err
	}

	return model.Find[models.Post](r, int64(id))
}
