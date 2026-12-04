package seeders

import (
	"context"
	"fmt"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/nestedset"

	"github.com/ozkanozcan/ozsuite-go-demo/models"
)

var All = []laravel.Seeder{
	{Name: "users", Run: users},
	{Name: "blog", Run: blog},
	{Name: "access", Run: access},
}

func users(ctx context.Context) error {
	for _, user := range []models.User{
		{Name: "Ada Admin", Email: "admin@example.com"},
		{Name: "Emre Editor", Email: "editor@example.com"},
		{Name: "Rita Reader", Email: "reader@example.com"},
	} {
		user.Password = "not-a-login"
		if err := model.Create(ctx, &user); err != nil {
			return err
		}
	}

	return nil
}

// demoTitles are the seeded posts: English and Turkish titles, so the slugs
// show the Turkish transliteration (Çalışma Şekli becomes calisma-sekli).
var demoTitles = []struct {
	locale, title, category string
}{
	{"en", "Hello from Laravel Go", "Go"},
	{"tr", "Çalışma Şekli", "Go"},
	{"en", "Routing in Five Minutes", "Go"},
	{"tr", "İstanbul'da Bir Gün", "Türkiye"},
	{"en", "Testing Without the Network", "Go"},
	{"tr", "Ağaç Yapıları ve İç İçe Kümeler", "Laravel"},
	{"en", "Sortable Tables", "Laravel"},
	{"tr", "Güzel Bir Sabah", "Türkiye"},
	{"en", "Filters From the Query String", "Laravel"},
	{"tr", "Öğle Yemeği Önerileri", "Travel"},
	{"en", "Caching Query Results", "Laravel"},
	{"tr", "Kapadokya Gezisi", "Türkiye"},
	{"en", "Revision History", "Go"},
	{"tr", "Şehirler ve İlçeler", "Türkiye"},
	{"en", "Search Across Models", "Laravel"},
	{"tr", "Haftalık Notlar", "Travel"},
	{"en", "Exporting to Excel", "Go"},
	{"tr", "Kış Tatili", "Travel"},
	{"en", "Charts From Trends", "Go"},
	{"tr", "Yeni Yıl Planları", "Travel"},
	{"en", "A Draft Post", "Laravel"},
	{"tr", "Taslak Yazı", "Go"},
	{"en", "Localized Routes", "Laravel"},
	{"tr", "Son Yazı", "Türkiye"},
}

func blog(ctx context.Context) error {
	categories, err := seedCategories(ctx)
	if err != nil {
		return err
	}

	// Posts spread over the last twelve months, so the trend chart has data.
	start := time.Date(2026, 1, 5, 9, 0, 0, 0, time.UTC)
	for i, item := range demoTitles {
		created := start.AddDate(0, i/2, (i%2)*11)
		post := models.Post{
			Locale:     item.locale,
			Title:      item.title,
			Body:       fmt.Sprintf("<p>%s. A demo post of the <strong>OzSuite</strong> showcase.</p>", item.title),
			Status:     "published",
			Views:      int64(37 * (i + 3) % 500),
			CategoryID: &categories[item.category].ID,
			CreatedAt:  created,
			UpdatedAt:  created,
		}
		if i == 0 {
			// The Blog page sanitizes the body with the purify view function.
			post.Body += `<script>alert("not sanitized")</script><img src="x" onerror="alert(1)">`
		}
		if i >= 20 && i <= 21 {
			post.Status = "draft"
		} else {
			post.PublishedAt = &created
		}
		if err := model.Create(ctx, &post); err != nil {
			return err
		}
	}

	return nil
}

// seedCategories builds the tree Blog > (Engineering > (Go, Laravel), Travel >
// Türkiye) and returns the leaves by name.
func seedCategories(ctx context.Context) (map[string]*models.Category, error) {
	root := &models.Category{Name: "Blog"}
	if err := nestedset.MakeRoot(ctx, root); err != nil {
		return nil, err
	}
	byName := map[string]*models.Category{}
	add := func(name string, parent *models.Category) (*models.Category, error) {
		c := &models.Category{Name: name}
		if err := nestedset.AppendTo(ctx, c, parent); err != nil {
			return nil, err
		}
		byName[name] = c

		return c, nil
	}

	engineering, err := add("Engineering", root)
	if err != nil {
		return nil, err
	}
	travel, err := add("Travel", root)
	if err != nil {
		return nil, err
	}
	for _, step := range []struct {
		name   string
		parent *models.Category
	}{{"Go", engineering}, {"Laravel", engineering}, {"Türkiye", travel}} {
		if _, err := add(step.name, step.parent); err != nil {
			return nil, err
		}
	}

	return byName, nil
}

// PostCount is the number of posts the blog seeder creates. They get the ids 1
// to PostCount in a fresh database; the public demo counts the posts above as
// created by visitors.
func PostCount() int { return len(demoTitles) }
