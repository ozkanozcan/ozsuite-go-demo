// Package categories holds the handler of the category tree page.
package categories

import (
	"github.com/ozkanozcan/ozsuite-go/laravelgo/nestedset"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/blog"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/models"
)

// Node is one row of the tree.
type Node struct {
	models.Category
	Depth       int
	Ancestors   []string
	Descendants int
	Posts       int
	PostsURL    string
}

// Page is the data of the categories page.
type Page struct {
	blog.Chrome
	Nodes  []Node
	Broken bool
}

// Index shows the category tree in one query with nestedset.WithDepth. The
// ancestors and the descendant counts come from the nested set bounds, and the
// number of posts counts the whole subtree.
func Index(r *web.Request) *web.Response {
	chrome, err := blog.NewChrome(r)
	if err != nil {
		return web.Fail(err)
	}
	leveled, err := nestedset.WithDepth(r, nestedset.DefaultOrder(model.Query[models.Category]()))
	if err != nil {
		return web.Fail(err)
	}
	nodes := make([]Node, 0, len(leveled))
	for _, item := range leveled {
		node, err := nodeOf(r, chrome, item)
		if err != nil {
			return web.Fail(err)
		}
		nodes = append(nodes, node)
	}
	broken, err := nestedset.IsBroken[models.Category](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("categories.index", Page{Chrome: chrome, Nodes: nodes, Broken: broken})
}

func nodeOf(r *web.Request, chrome blog.Chrome, item nestedset.Leveled[models.Category]) (Node, error) {
	category := item.Model
	ancestors, err := nestedset.Ancestors(r, &category)
	if err != nil {
		return Node{}, err
	}
	names := make([]string, 0, len(ancestors))
	for _, a := range ancestors {
		names = append(names, a.Name)
	}
	subtree, err := nestedset.DescendantsAndSelf(r, &category)
	if err != nil {
		return Node{}, err
	}
	ids := make([]int64, 0, len(subtree))
	for _, c := range subtree {
		ids = append(ids, c.ID)
	}
	posts, err := model.Query[models.Post]().WhereIn("category_id", ids).Count(r)
	if err != nil {
		return Node{}, err
	}

	return Node{
		Category: category, Depth: item.Depth, Ancestors: names,
		Descendants: int(category.DescendantCount()), Posts: posts,
		PostsURL: chrome.IndexURL + "?category=" + itoa(category.ID),
	}, nil
}
