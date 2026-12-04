package posts

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/ozkanozcan/ozsuite-go-demo/handlers/blog"
	"github.com/ozkanozcan/ozsuite-go-demo/models"
	"github.com/ozkanozcan/ozsuite-go-demo/ozsuite"
)

// PostForm is the input of the post editor.
type PostForm struct {
	Title      string `json:"title"`
	Body       string `json:"body"`
	Status     string `json:"status"`
	Locale     string `json:"locale"`
	CategoryID int64  `json:"category_id"`
}

// Rules validates the editor input.
func (f *PostForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(160)),
		rule.Field(&f.Body, rule.Required, ozsuite.OnPublic(rule.Max(MaxPublicBody))),
		rule.Field(&f.Status, rule.Required, rule.In("published", "draft")),
		rule.Field(&f.Locale, rule.Required, rule.In("en", "tr")),
		rule.Field(&f.CategoryID, rule.Required, rule.Exists("categories", "id")),
	)
}

// FormPage is the data of the create and edit forms.
type FormPage struct {
	blog.Chrome
	Post       blog.PostRow
	Categories []blog.Option
	Statuses   []string
	Action     string
	Method     string
	Heading    string
}

func formPage(r *web.Request, post blog.PostRow, action, method, heading string) (FormPage, error) {
	chrome, err := blog.NewChrome(r)
	if err != nil {
		return FormPage{}, err
	}
	options, err := blog.CategoryOptions(r)
	if err != nil {
		return FormPage{}, err
	}

	return FormPage{
		Chrome: chrome, Post: post, Categories: options, Statuses: models.PostStatuses,
		Action: action, Method: method, Heading: heading,
	}, nil
}

// Create shows the form of a new post.
func Create(r *web.Request) *web.Response {
	action, err := blog.URL(r, "posts.store")
	if err != nil {
		return web.Fail(err)
	}
	page, err := formPage(r, blog.PostRow{Post: models.Post{Status: "draft", Locale: blog.Locale(r)}}, action, "POST", blog.LabelsFor(blog.Locale(r)).NewPost)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("posts.create", page)
}

// Store creates a post. The slug package fills the slug from the title.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[PostForm]()
	if err != nil {
		return web.Fail(err)
	}
	post := models.Post{
		Title: form.Title, Body: form.Body, Status: form.Status, Locale: form.Locale, CategoryID: &form.CategoryID,
	}
	if post.Status == "published" {
		now := date.Now(r)
		post.PublishedAt = &now
	}
	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}
	if err := trimVisitorPosts(r); err != nil {
		return web.Fail(err)
	}
	row, err := blog.Row(r, post)
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(row.URL).With("status", "The post was created. The query cache of posts was flushed.")
}

// Edit shows the form of an existing post.
func Edit(r *web.Request) *web.Response {
	post, err := postFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	row, err := blog.Row(r, post)
	if err != nil {
		return web.Fail(err)
	}
	action, err := blog.URL(r, "posts.update", "post", row.HashID)
	if err != nil {
		return web.Fail(err)
	}
	page, err := formPage(r, row, action, "PUT", blog.LabelsFor(blog.Locale(r)).EditPost)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("posts.edit", page)
}

// Update changes the title, body, status, locale and category of a post. The
// revisionable listener stores one revision per changed column, with the user
// who made the change, and querycache flushes the cached posts.
func Update(r *web.Request) *web.Response {
	post, err := postFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[PostForm]()
	if err != nil {
		return web.Fail(err)
	}
	values := db.Values{
		"title": form.Title, "body": form.Body, "status": form.Status,
		"locale": form.Locale, "category_id": form.CategoryID,
	}
	if form.Status == "published" && post.PublishedAt == nil {
		values["published_at"] = date.Now(r)
	}
	if err := model.Update(r, &post, values); err != nil {
		return web.Fail(err)
	}
	if err := trimRevisions(r); err != nil {
		return web.Fail(err)
	}
	row, err := blog.Row(r, post)
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(row.URL).With("status", "The post was saved. See the revision history below.")
}
