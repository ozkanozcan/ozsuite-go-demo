// Package insights shows the trend package: posts and views per month.
package insights

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/trend"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/models"
)

// seededYear is the year the demo posts are spread over.
const seededYear = 2026

// Trends are the aggregates of the posts of one year, one value per month
// (a month without posts is 0).
type Trends struct {
	Posts, Views, AverageViews []trend.Value
}

// Row is one month of the data table.
type Row struct {
	Month        string
	Posts        int
	Views        int
	AverageViews int
}

type page struct {
	Year       int
	Rows       []Row
	PostsChart chart
	ViewsChart chart
	TotalPosts int
	TotalViews int
	Busiest    string
}

// Show renders the posts and views of a year (?year=, the seeded year by default).
func Show(r *web.Request) *web.Response {
	year := seededYear
	if y, err := strconv.Atoi(r.URL.Query().Get("year")); err == nil && y >= 2000 && y <= 2100 {
		year = y
	}

	t, err := Monthly(r, year)
	if err != nil {
		return web.Fail(err)
	}

	p := page{Year: year}
	best := -1.0
	for i, posts := range t.Posts {
		row := Row{
			Month:        posts.Date,
			Posts:        int(posts.Aggregate),
			Views:        int(t.Views[i].Aggregate),
			AverageViews: int(t.AverageViews[i].Aggregate),
		}
		p.Rows = append(p.Rows, row)
		p.TotalPosts += row.Posts
		p.TotalViews += row.Views
		if t.Views[i].Aggregate > best {
			best, p.Busiest = t.Views[i].Aggregate, row.Month
		}
	}
	p.PostsChart = newChart("Posts per month", t.Posts)
	p.ViewsChart = newChart("Views per month", t.Views)

	return web.View("insights", p)
}

// Monthly returns the number of posts, the sum of their views and the average
// views per month of year.
func Monthly(ctx context.Context, year int) (Trends, error) {
	start := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(year, time.December, 31, 23, 59, 59, 0, time.UTC)
	perMonth := trend.Model(model.Query[models.Post]()).Between(start, end).PerMonth()

	var (
		t   Trends
		err error
	)
	if t.Posts, err = perMonth.Count(ctx); err != nil {
		return t, err
	}
	if t.Views, err = perMonth.Sum(ctx, "views"); err != nil {
		return t, err
	}
	t.AverageViews, err = perMonth.Average(ctx, "views")

	return t, err
}
