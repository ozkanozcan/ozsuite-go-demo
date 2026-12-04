package posts

import (
	"context"
	"slices"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/querycache"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"github.com/ozkanozcan/ozsuite-go-demo/database/seeders"
	"github.com/ozkanozcan/ozsuite-go-demo/models"
	"github.com/ozkanozcan/ozsuite-go-demo/ozsuite"
)

// Caps of the public demo on what visitors write to the blog.
const (
	// MaxPublicBody is the longest post body, in characters.
	MaxPublicBody = 20000
	// MaxVisitorPosts is how many posts visitors may have created at once;
	// creating one more drops the oldest.
	MaxVisitorPosts = 50
	// MaxRevisions is how many revisions the posts keep in all; an edit that
	// goes over drops the oldest.
	MaxRevisions = 500
)

// trimVisitorPosts drops the oldest posts that visitors created, with their
// revisions, beyond MaxVisitorPosts. It does nothing outside the public demo.
func trimVisitorPosts(ctx context.Context) error {
	if !ozsuite.IsPublic(ctx) {
		return nil
	}
	ids, err := model.Query[models.Post]().Where("id", ">", seeders.PostCount()).OrderByDesc("id").Pluck[int64](ctx, "id")
	if err != nil || len(ids) <= MaxVisitorPosts {
		return err
	}
	dropped := ids[MaxVisitorPosts:]
	if _, err := db.Table("revisions").
		WhereEq("revisionable_type", model.MorphName[models.Post]()).
		WhereIn("revisionable_id", dropped).
		Delete(ctx); err != nil {
		return err
	}
	if _, err := model.Query[models.Post]().WhereIn("id", dropped).Delete(ctx); err != nil {
		return err
	}
	// A bulk delete fires no model events, so the cached pages are flushed here.
	_, err = querycache.FlushModel(ctx, models.Post{})

	return err
}

// trimRevisions drops the oldest revisions beyond MaxRevisions. It does
// nothing outside the public demo.
func trimRevisions(ctx context.Context) error {
	if !ozsuite.IsPublic(ctx) {
		return nil
	}
	ids, err := db.Table("revisions").OrderByDesc("id").Pluck[int64](ctx, "id")
	if err != nil || len(ids) <= MaxRevisions {
		return err
	}
	dropped := slices.Clone(ids[MaxRevisions:])
	_, err = db.Table("revisions").WhereIn("id", dropped).Delete(ctx)

	return err
}
