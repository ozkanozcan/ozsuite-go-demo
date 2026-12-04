package models

import (
	"context"
	"time"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/modelfilter"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/revisionable"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/slug"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Post is a blog post of the demo. Locale is "en" or "tr".
type Post struct {
	ID          int64      `json:"id"`
	CategoryID  *int64     `json:"category_id"`
	Locale      string     `json:"locale"`
	Title       string     `json:"title"`
	Slug        string     `json:"slug"`
	Body        string     `json:"body"`
	Status      string     `json:"status"`
	Views       int64      `json:"views"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// PostStatuses are the values of Post.Status.
var PostStatuses = []string{"published", "draft"}

// SlugField makes Post sluggable: the slug package fills Slug from Title.
func (p *Post) SlugField() *string { return &p.Slug }

// SlugSources builds the slug from the title.
func (p *Post) SlugSources() []slug.Source { return []slug.Source{slug.Column("title", p.Title)} }

// Creating fills the slug of a new post.
func (p *Post) Creating(ctx context.Context) error { return slug.Creating(ctx, p) }

// Updating refreshes the slug when the title changes.
func (p *Post) Updating(ctx context.Context, v db.Values) error { return slug.Updating(ctx, p, v) }

// RevisionOptions keeps the history of what an editor changes, not of the
// counters and timestamps the application maintains.
func (Post) RevisionOptions() revisionable.Options {
	return revisionable.Options{
		Keep:                []string{"title", "body", "status", "locale", "category_id"},
		FormattedFieldNames: map[string]string{"category_id": "category"},
	}
}

// RevisionRelations shows the category of a revision by name.
func (Post) RevisionRelations() []revisionable.Relation {
	return []revisionable.Relation{
		revisionable.RelatedModel[Category]("category_id", func(c *Category) string { return c.Name }),
	}
}

// ModelFilter is the filter of posts without a category subtree.
func (*Post) ModelFilter() *modelfilter.Filter[Post] { return PostFilter(nil) }

// PostFilter maps the keys of a query string to post queries: status, locale,
// title (contains) and category. The category key matches the posts of the
// categories in categoryIDs, which the caller resolves with nestedset as the
// chosen category and its descendants.
func PostFilter(categoryIDs []int64) *modelfilter.Filter[Post] {
	return modelfilter.NewFilter[Post]().
		Method("status", func(q *model.Builder[Post], v any) *model.Builder[Post] {
			text, _ := modelfilter.String(v)
			return q.WhereEq("status", text)
		}).
		Method("locale", func(q *model.Builder[Post], v any) *model.Builder[Post] {
			text, _ := modelfilter.String(v)
			return q.WhereEq("locale", text)
		}).
		Method("title", func(q *model.Builder[Post], v any) *model.Builder[Post] {
			text, _ := modelfilter.String(v)
			return modelfilter.WhereLike(q, "title", text)
		}).
		Method("category", func(q *model.Builder[Post], _ any) *model.Builder[Post] {
			return q.WhereIn("category_id", categoryIDs)
		})
}
