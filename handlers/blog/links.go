package blog

import (
	"context"
	"strings"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/hashids"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/localization"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/nestedset"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/models"
)

// Locale returns the locale of the request: en without a prefix, else the
// prefix of the URL.
func Locale(r *web.Request) string { return localization.For(r).Locale() }

// Prefixed reports whether the request came in under a locale prefix such as
// /tr/posts or /en/posts.
func Prefixed(r *web.Request) bool {
	path := r.URL.Path

	return strings.HasPrefix(path, "/en/") || strings.HasPrefix(path, "/tr/")
}

// RouteName returns the name of the blog route key in the group the request is
// served from: tr.posts.index under /tr, en.posts.index for /posts and
// redirect.en.posts.index for /en/posts, so a visitor stays under his prefix.
func RouteName(r *web.Request, key string) string {
	name := Locale(r) + "." + key
	if r.RouteIs("redirect.*") {
		name = "redirect." + name
	}

	return name
}

// URL returns the URL of the blog route key, with the route's parameters as
// names and values in pairs.
func URL(r *web.Request, key string, params ...any) (string, error) {
	return urls.Route(r, RouteName(r, key), params...)
}

// Chrome is what every blog page needs: the labels and the links of the
// navigation, in the locale and under the prefix of the request.
type Chrome struct {
	L             Labels
	Locale        string
	IndexURL      string
	CategoriesURL string
	SearchURL     string
	NewURL        string
	FlushURL      string
}

// NewChrome builds the chrome of a request.
func NewChrome(r *web.Request) (Chrome, error) {
	c := Chrome{L: LabelsFor(Locale(r)), Locale: Locale(r)}
	for target, key := range map[*string]string{
		&c.IndexURL: "posts.index", &c.CategoriesURL: "posts.categories",
		&c.SearchURL: "posts.search", &c.NewURL: "posts.create", &c.FlushURL: "posts.flush",
	} {
		url, err := URL(r, key)
		if err != nil {
			return c, err
		}
		*target = url
	}

	return c, nil
}

// PostRow is a post with the links and names a page shows for it.
type PostRow struct {
	models.Post
	// HashID is the id of the post in its URL.
	HashID string
	// URL is the link to the post.
	URL string
	// Category is the name of the category, empty without one.
	Category string
}

// Rows turns posts into rows, naming each category with one query.
func Rows(r *web.Request, posts []models.Post) ([]PostRow, error) {
	names, err := categoryNames(r, posts)
	if err != nil {
		return nil, err
	}
	rows := make([]PostRow, 0, len(posts))
	for _, post := range posts {
		row, err := Row(r, post)
		if err != nil {
			return nil, err
		}
		if post.CategoryID != nil {
			row.Category = names[*post.CategoryID]
		}
		rows = append(rows, row)
	}

	return rows, nil
}

// Row builds the row of one post, without its category name.
func Row(r *web.Request, post models.Post) (PostRow, error) {
	id, err := hashids.Encode(r, uint64(post.ID))
	if err != nil {
		return PostRow{}, err
	}
	url, err := urls.Route(r, RouteName(r, "posts.show"), "post", id, "slug", post.Slug)
	if err != nil {
		return PostRow{}, err
	}

	return PostRow{Post: post, HashID: id, URL: url}, nil
}

func categoryNames(r *web.Request, posts []models.Post) (map[int64]string, error) {
	var ids []int64
	for _, post := range posts {
		if post.CategoryID != nil {
			ids = append(ids, *post.CategoryID)
		}
	}
	names := map[int64]string{}
	if len(ids) == 0 {
		return names, nil
	}
	categories, err := model.Query[models.Category]().WhereIn("id", ids).Get(r)
	if err != nil {
		return nil, err
	}
	for _, c := range categories {
		names[c.ID] = c.Name
	}

	return names, nil
}

// CategoryPath returns the categories of a post from the top down, without the
// root of the tree (the blog itself). It uses the nested set, one query.
func CategoryPath(ctx context.Context, categoryID *int64) ([]models.Category, error) {
	if categoryID == nil {
		return nil, nil
	}
	category, err := model.Find[models.Category](ctx, *categoryID)
	if err != nil {
		return nil, err
	}
	path, err := nestedset.AncestorsAndSelf(ctx, &category)
	if err != nil {
		return nil, err
	}
	kept := path[:0]
	for _, c := range path {
		if !c.IsRoot() {
			kept = append(kept, c)
		}
	}

	return kept, nil
}

// Option is a category as a menu entry, indented by its depth in the tree.
type Option struct {
	ID    int64
	Label string
}

// CategoryOptions lists every category in tree order with its depth, the
// nested set's WithDepth in one query.
func CategoryOptions(ctx context.Context) ([]Option, error) {
	leveled, err := nestedset.WithDepth(ctx, nestedset.DefaultOrder(model.Query[models.Category]()))
	if err != nil {
		return nil, err
	}
	options := make([]Option, 0, len(leveled))
	for _, item := range leveled {
		options = append(options, Option{ID: item.Model.ID, Label: strings.Repeat("- ", item.Depth) + item.Model.Name})
	}

	return options, nil
}

// Decode turns a hashid back into the id it stands for.
func Decode(ctx context.Context, id string) (uint64, error) {
	return hashids.From(ctx).DecodeOne(id)
}
