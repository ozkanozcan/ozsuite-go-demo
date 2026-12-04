package models

import (
	"context"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/nestedset"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/slug"
	"go.laravel.com/db"
)

// Category is a blog category, kept as a nested set tree.
type Category struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
	nestedset.Node
}

// SlugField makes Category sluggable.
func (c *Category) SlugField() *string { return &c.Slug }

// SlugSources builds the slug from the name.
func (c *Category) SlugSources() []slug.Source { return []slug.Source{slug.Column("name", c.Name)} }

// IdentifiableName is the name a revision shows for a category.
func (c *Category) IdentifiableName() string { return c.Name }

// Creating fills the slug and places a new category in the tree.
func (c *Category) Creating(ctx context.Context) error {
	if err := slug.Creating(ctx, c); err != nil {
		return err
	}

	return nestedset.Creating(ctx, c)
}

// Updating moves the category when its parent changes.
func (c *Category) Updating(ctx context.Context, v db.Values) error {
	return nestedset.Updating(ctx, c, v)
}
