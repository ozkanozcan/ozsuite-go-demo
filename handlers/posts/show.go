package posts

import (
	"net/http"

	"go.laravel.com/web"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/blog"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/models"
)

// ShowPage is the data of a post page.
type ShowPage struct {
	blog.Chrome
	Post      blog.PostRow
	Decoded   uint64
	Category  []models.Category
	Revisions []revisionRow
	EditURL   string
}

// Show renders a post: the sanitized body, its hashid and what the hashid
// decodes to, and the revision history. The breadcrumbs of the page (Home /
// Blog / category path / post) come from the trail the blog defines.
func Show(r *web.Request) *web.Response {
	post, err := postFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	row, err := blog.Row(r, post)
	if err != nil {
		return web.Fail(err)
	}
	if slug := r.PathValue("slug"); slug != post.Slug {
		return web.Redirect(row.URL).WithStatus(http.StatusMovedPermanently)
	}
	chrome, err := blog.NewChrome(r)
	if err != nil {
		return web.Fail(err)
	}
	decoded, err := blog.Decode(r, row.HashID)
	if err != nil {
		return web.Fail(err)
	}
	path, err := blog.CategoryPath(r, post.CategoryID)
	if err != nil {
		return web.Fail(err)
	}
	if len(path) > 0 {
		row.Category = path[len(path)-1].Name
	}
	revisions, err := revisionsOf(r, post, chrome.L.Guest)
	if err != nil {
		return web.Fail(err)
	}
	edit, err := blog.URL(r, "posts.edit", "post", row.HashID)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("posts.show", ShowPage{
		Chrome: chrome, Post: row, Decoded: decoded, Category: path, Revisions: revisions, EditURL: edit,
	})
}
