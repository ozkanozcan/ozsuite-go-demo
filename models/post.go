package models

import (
	"context"
	"time"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/slug"
	"go.laravel.com/db"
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

// SlugField makes Post sluggable: the slug package fills Slug from Title.
func (p *Post) SlugField() *string { return &p.Slug }

// SlugSources builds the slug from the title.
func (p *Post) SlugSources() []slug.Source { return []slug.Source{slug.Column("title", p.Title)} }

// Creating fills the slug of a new post.
func (p *Post) Creating(ctx context.Context) error { return slug.Creating(ctx, p) }

// Updating refreshes the slug when the title changes.
func (p *Post) Updating(ctx context.Context, v db.Values) error { return slug.Updating(ctx, p, v) }
