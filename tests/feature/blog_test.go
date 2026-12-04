package feature_test

import (
	"context"
	"net/url"
	"strconv"
	"testing"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/hashids"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/nestedset"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/revisionable"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/blog"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/models"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/tests"
)

// blogClient builds the app with the users and the blog seeded.
func blogClient(t *testing.T) *laraveltest.Client {
	t.Helper()

	return tests.New(t).Seed("users", "blog")
}

func postTitled(t *testing.T, c *laraveltest.Client, title string) models.Post {
	t.Helper()
	post, err := model.Query[models.Post]().WhereEq("title", title).First(c.Context())
	if err != nil {
		t.Fatalf("post %q: %v", title, err)
	}

	return post
}

func categoryNamed(t *testing.T, c *laraveltest.Client, name string) models.Category {
	t.Helper()
	category, err := model.Query[models.Category]().WhereEq("name", name).First(c.Context())
	if err != nil {
		t.Fatalf("category %q: %v", name, err)
	}

	return category
}

func hashidOf(t *testing.T, ctx context.Context, id int64) string {
	t.Helper()
	hash, err := hashids.Encode(ctx, uint64(id))
	if err != nil {
		t.Fatal(err)
	}

	return hash
}

func editForm(post models.Post, title string) url.Values {
	return url.Values{
		"title": {title}, "body": {post.Body}, "status": {post.Status},
		"locale": {post.Locale}, "category_id": {strconv.FormatInt(*post.CategoryID, 10)},
	}
}

func TestSlugTransliteratesTurkishTitles(t *testing.T) {
	c := blogClient(t)

	// The seeded title is Çalışma Şekli.
	post := postTitled(t, c, "Çalışma Şekli")
	if post.Slug != "calisma-sekli" {
		t.Fatalf("slug = %q, want calisma-sekli", post.Slug)
	}
	if got := postTitled(t, c, "İstanbul'da Bir Gün").Slug; got != "istanbulda-bir-gun" {
		t.Fatalf("slug = %q, want istanbulda-bir-gun", got)
	}

	// A second post with the same title gets the next free slug, and the form
	// stores through the slug hook.
	form := editForm(post, "Çalışma Şekli")
	c.Post("/posts", form).AssertOK().AssertSee("calisma-sekli-2")
	if _, err := model.Query[models.Post]().WhereEq("slug", "calisma-sekli-2").First(c.Context()); err != nil {
		t.Fatalf("the second slug was not stored: %v", err)
	}
	// Editing does not move the slug: the URL stays stable.
	c.Put("/posts/"+hashidOf(t, c.Context(), post.ID), editForm(post, "Başka Başlık")).AssertOK()
	if got := postTitled(t, c, "Başka Başlık").Slug; got != "calisma-sekli" {
		t.Fatalf("slug after the edit = %q", got)
	}
}

func TestHashidURLsRoundTrip(t *testing.T) {
	c := blogClient(t)
	post := postTitled(t, c, "Çalışma Şekli")
	hash := hashidOf(t, c.Context(), post.ID)

	if hash == strconv.FormatInt(post.ID, 10) {
		t.Fatal("the hashid is the plain id")
	}
	if decoded, err := hashids.From(c.Context()).DecodeOne(hash); err != nil || int64(decoded) != post.ID {
		t.Fatalf("decoded = %d, %v", decoded, err)
	}

	// The index links to the hashid URL and the page shows what it decodes to.
	c.Get("/posts?sort=id&direction=asc").AssertOK().AssertSee("/posts/" + hash + "/calisma-sekli")
	c.Get("/posts/" + hash + "/calisma-sekli").AssertOK().
		AssertSee(hash).AssertSee("decodes to id").AssertSeeHTML("<code>" + strconv.FormatInt(post.ID, 10) + "</code>")

	// Without the slug, or with a wrong one, the page redirects to the canonical URL.
	c.WithoutRedirects().Get("/posts/" + hash).AssertMovedPermanently().AssertRedirectContains("/posts/" + hash + "/calisma-sekli")
	c.WithoutRedirects().Get("/posts/" + hash + "/old-title").AssertMovedPermanently()

	// A plain number or a tampered id is not an id.
	c.Get("/posts/" + strconv.FormatInt(post.ID, 10)).AssertNotFound()
	c.Get("/posts/" + hash + "x/calisma-sekli").AssertNotFound()
}

func TestPostPageHasBreadcrumbsAndSanitizedBody(t *testing.T) {
	c := blogClient(t)
	post := postTitled(t, c, "Çalışma Şekli")

	res := c.Get("/posts/" + hashidOf(t, c.Context(), post.ID) + "/calisma-sekli").AssertOK()
	// Home / Blog / category path (without the root) / post.
	res.AssertSeeInOrder(`<li class="breadcrumb-item"><a href="/">Home</a></li>`, ">Blog</a>", ">Engineering</a>", ">Go</a>", "Çalışma Şekli</li>")
	res.AssertSee(`"@type":"BreadcrumbList"`).AssertSee(`"name":"Engineering"`).AssertSee(`"name":"Çalışma Şekli"`)

	// The first seeded post carries a script and an onerror handler.
	first := postTitled(t, c, "Hello from Laravel Go")
	body := c.Get("/posts/" + hashidOf(t, c.Context(), first.ID) + "/hello-from-laravel-go").AssertOK()
	body.AssertSee("<strong>OzSuite</strong>").AssertDontSee("alert(").AssertDontSee("onerror")
}

func TestIndexSortsByTheQueryString(t *testing.T) {
	c := blogClient(t)

	asc := c.Get("/posts?sort=title&direction=asc").AssertOK()
	asc.AssertSee("A Draft Post").AssertDontSee("Şehirler ve İlçeler")
	asc.AssertSee("sort=title&amp;direction=desc") // the header link flips the direction

	desc := c.Get("/posts?sort=title&direction=desc").AssertOK()
	desc.AssertSeeInOrder("Şehirler ve İlçeler", "İstanbul&#39;da Bir Gün").AssertDontSee("A Draft Post")

	// A column the model does not allow is ignored: the default order (id, newest first) applies.
	c.Get("/posts?sort=body&direction=asc").AssertOK().AssertSee(`order by "posts"."id" desc`).AssertDontSee(`"posts"."body"`)
	c.Get("/posts?sort=title;drop&direction=asc").AssertOK().AssertSee(`order by "posts"."id" desc`)
}

func TestFiltersNarrowTheIndex(t *testing.T) {
	c := blogClient(t)

	drafts := c.Get("/posts?status=draft").AssertOK()
	drafts.AssertSee("A Draft Post").AssertSee("Taslak Yazı").AssertDontSee("Hello from Laravel Go").AssertSee("2 posts")

	c.Get("/posts?locale=tr&title=Yeni").AssertOK().AssertSee("Yeni Yıl Planları").AssertDontSee("Kış Tatili").AssertSee("1 posts")
	c.Get("/posts?title=Revision").AssertOK().AssertSee("Revision History").AssertDontSee("Charts From Trends")
	c.Get("/posts?title=nothing-like-this").AssertOK().AssertSee("No posts match these filters.")
	c.Get("/posts").AssertOK().AssertSee("24 posts")
}

func TestCategoryFilterIncludesDescendants(t *testing.T) {
	c := blogClient(t)
	engineering := categoryNamed(t, c, "Engineering")
	blogRoot := categoryNamed(t, c, "Blog")
	travel := categoryNamed(t, c, "Travel")
	id := func(category models.Category) string { return strconv.FormatInt(category.ID, 10) }

	// Engineering has no posts of its own, its children Go and Laravel do.
	res := c.Get("/posts?locale=tr&category=" + id(engineering)).AssertOK()
	res.AssertSee("Çalışma Şekli").AssertSee("Ağaç Yapıları ve İç İçe Kümeler").AssertSee("Taslak Yazı").AssertSee("3 posts")
	res.AssertDontSee("Kapadokya Gezisi").AssertDontSee("Hello from Laravel Go")

	// Travel holds Türkiye, a child.
	c.Get("/posts?locale=tr&sort=id&direction=asc&category=" + id(travel)).AssertOK().AssertSee("Kapadokya Gezisi").AssertSee("Kış Tatili")

	// The root holds everything below it.
	c.Get("/posts?category=" + id(blogRoot)).AssertOK().AssertSee("24 posts")
	c.Get("/posts?category=9999").AssertOK().AssertSee("No posts match these filters.")

	// The same subtree through the nested set API.
	subtree, err := nestedset.DescendantsAndSelf(c.Context(), &engineering)
	if err != nil || len(subtree) != 3 {
		t.Fatalf("subtree = %d rows, %v", len(subtree), err)
	}
}

func TestCategoryTreePage(t *testing.T) {
	c := blogClient(t)

	res := c.Get("/posts/categories").AssertOK()
	res.AssertSeeInOrder(">Blog</a>", ">Engineering</a>", ">Go</a>", ">Laravel</a>", ">Travel</a>", ">Türkiye</a>")
	res.AssertSee("Blog / Engineering").AssertSee("Blog / Travel").AssertSee("the tree is consistent")
	res.AssertSee("<td>24</td>") // the root counts the posts of the whole subtree

	ancestors, err := nestedset.Ancestors(c.Context(), ptr(categoryNamed(t, c, "Türkiye")))
	if err != nil || len(ancestors) != 2 || ancestors[1].Name != "Travel" {
		t.Fatalf("ancestors = %v, %v", ancestors, err)
	}
}

func ptr[T any](v T) *T { return &v }

func TestQueryCacheServesRepeatsAndFlushesOnWrites(t *testing.T) {
	c := blogClient(t)
	const page = "/posts?status=draft&sort=id&direction=asc"

	c.Get(page).AssertOK().AssertSee("MISS:").AssertDontSee("HIT:")
	c.Get(page).AssertOK().AssertSee("HIT:").AssertDontSee("MISS:")
	if got := blog.CacheOf(c.Context()).Totals(); got.Hits != 1 || got.Misses != 1 {
		t.Fatalf("totals = %+v, want 1 hit and 1 miss", got)
	}
	// Another query is a miss of its own.
	c.Get("/posts?status=published").AssertOK().AssertSee("MISS:")

	// A write flushes the cache: the next read runs the query again.
	post := postTitled(t, c, "A Draft Post")
	c.Put("/posts/"+hashidOf(t, c.Context(), post.ID), editForm(post, "A Draft Post, Edited")).AssertOK()
	c.Get(page).AssertOK().AssertSee("MISS:").AssertSee("A Draft Post, Edited")
	c.Get(page).AssertOK().AssertSee("HIT:")

	// So does the flush button.
	c.Post("/posts/cache/flush", nil).AssertOK().AssertSee("The query cache was flushed.")
	c.Get(page).AssertOK().AssertSee("MISS:")
}

func TestEditingRecordsRevisions(t *testing.T) {
	c := blogClient(t)
	editor, err := model.Query[models.User]().WhereEq("email", "editor@example.com").First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	post := postTitled(t, c, "Çalışma Şekli")
	hash := hashidOf(t, c.Context(), post.ID)

	// A change that edits nothing records nothing.
	c.ActingAs(&editor).Put("/posts/"+hash, editForm(post, post.Title)).AssertOK()
	if n, _ := revisionable.History(post).Count(c.Context()); n != 0 {
		t.Fatalf("%d revisions for an edit that changed nothing", n)
	}

	form := editForm(post, "Yeni Çalışma Şekli")
	form.Set("status", "draft")
	c.ActingAs(&editor).Put("/posts/"+hash, form).AssertOK()

	history, err := revisionable.History(post).OrderBy("id").Get(c.Context())
	if err != nil || len(history) != 2 {
		t.Fatalf("history = %v, %v", history, err)
	}
	if history[0].Key != "title" || history[1].Key != "status" {
		t.Fatalf("keys = %q, %q", history[0].Key, history[1].Key)
	}
	if history[0].UserID == nil || *history[0].UserID != editor.ID {
		t.Fatalf("the revision does not name the editor: %v", history[0].UserID)
	}

	// The post page shows who changed what, from which value to which.
	res := c.Get("/posts/" + hash + "/calisma-sekli").AssertOK()
	res.AssertSee("Revision history").AssertSee("Emre Editor").AssertSee("title").AssertSee("status")
	res.AssertSeeHTML(`<span class="diff-old">Çalışma Şekli</span>`).AssertSeeHTML(`<span class="diff-new">Yeni Çalışma Şekli</span>`)
	res.AssertSeeHTML(`<span class="diff-old">published</span>`).AssertSeeHTML(`<span class="diff-new">draft</span>`)
}

func TestInvalidEditsAreRefused(t *testing.T) {
	c := blogClient(t)
	post := postTitled(t, c, "Çalışma Şekli")
	form := editForm(post, "")
	form.Set("status", "archived")

	c.From("/posts/"+hashidOf(t, c.Context(), post.ID)+"/edit").Put("/posts/"+hashidOf(t, c.Context(), post.ID), form).AssertRedirectBackWithErrors("title", "status")
	if n, _ := revisionable.History(post).Count(c.Context()); n != 0 {
		t.Fatalf("a refused edit stored %d revisions", n)
	}
}

func TestSearchFindsPostsAndCategories(t *testing.T) {
	c := blogClient(t)

	res := c.Get("/posts/search?q=laravel").AssertOK()
	res.AssertSeeHTML(`<span class="type post">Post</span>`).AssertSeeHTML(`<span class="type category">Category</span>`)
	res.AssertSee("Hello from Laravel Go").AssertSee(">Laravel</a>").AssertSee("Category: 1").AssertSee("Post: ")

	c.Get("/posts/search?q=zzzzzz").AssertOK().AssertSee("Nothing found.")
	c.Get("/posts/search").AssertOK().AssertSee("Search")
}

func TestTheBlogIsLocalized(t *testing.T) {
	c := blogClient(t)

	// No redirect and no loop: the hidden default locale, its prefixed copy and Turkish all answer 200.
	plain := c.WithoutRedirects()
	plain.Get("/posts").AssertOK()
	plain.Get("/en/posts").AssertOK()
	plain.Get("/tr/posts").AssertOK()

	en := c.Get("/posts").AssertOK()
	en.AssertSee("Categories").AssertSee("New post").AssertSee("24 posts").AssertSee(`<html lang="en">`)
	en.AssertSee("/tr/posts") // the language switch

	tr := c.Get("/tr/posts?sort=id&direction=asc").AssertOK()
	tr.AssertSee("Kategoriler").AssertSee("Yeni yazı").AssertSee(`<html lang="tr">`).AssertSee("Ana sayfa")
	tr.AssertSee("Çalışma Şekli").AssertDontSee("Hello from Laravel Go").AssertSee("12 posts")
	tr.AssertSee(`href="http://example.com/posts`) // the switch back to English
	tr.AssertSee("/tr/posts/")                     // the links stay under the prefix

	// Turkish posts only, until the visitor asks for all of them.
	c.Get("/tr/posts?locale=all").AssertOK().AssertSee("24 posts")
	c.Get("/en/posts").AssertOK().AssertSee("12 posts").AssertDontSee("Çalışma Şekli")

	// The other blog pages are reachable under the prefix too, with Turkish labels.
	c.Get("/tr/posts/categories").AssertOK().AssertSee("Kategori ağacı")
	c.Get("/tr/posts/search?q=laravel").AssertOK().AssertSee("Sonuç")
	post := postTitled(t, c, "Çalışma Şekli")
	trPage := c.Get("/tr/posts/" + hashidOf(t, c.Context(), post.ID) + "/calisma-sekli").AssertOK()
	trPage.AssertSee("Revizyon geçmişi").AssertSee("çözülünce id").AssertSee("Ana sayfa")
}
