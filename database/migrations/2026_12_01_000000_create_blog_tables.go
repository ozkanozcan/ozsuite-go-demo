package migrations

import (
	"context"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/nestedset"
	"go.laravel.com/schema"
)

func createBlogTables(ctx context.Context) error {
	err := schema.Create(ctx, "categories", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("slug").Unique()
		nestedset.Columns(table)
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "posts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("category_id").Nullable()
		table.String("locale").Default("en")
		table.String("title")
		table.String("slug").Unique()
		table.Text("body")
		table.String("status").Default("draft")
		table.Integer("views").Default(0)
		table.Timestamp("published_at").Nullable()
		table.Timestamps()
	})
}
