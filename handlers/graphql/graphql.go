// Package graphql shows the GraphQL endpoint that the lighthouse package mounts.
package graphql

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/lighthouse"
	"go.laravel.com/web"

	graphqlschema "github.com/ozkanozcan/ozsuite-laravel-go-demo/resources/graphql"
)

// Example is a query, run against the endpoint on the server.
type Example struct {
	Title       string
	Description string
	Query       string
	Variables   map[string]any
	// Result is the endpoint's answer, indented.
	Result string
	// Curl is the same request as a command line.
	Curl string
}

// Page is the data of the graphql view.
type Page struct {
	Endpoint string
	Group    string
	Schema   string
	Examples []Example
}

// examples are the queries of the page. They run in this order.
var examples = []Example{
	{
		Title:       "A page of posts",
		Description: "postsPage uses @paginate: first and page arguments, the paginatorInfo block and a generated orderBy argument.",
		Query: `{
  postsPage(first: 3, orderBy: [{column: VIEWS, order: DESC}]) {
    paginatorInfo { total currentPage lastPage }
    data { id title views }
  }
}`,
	},
	{
		Title:       "One post and its category",
		Description: "post uses @find with a slug, category is a @belongsTo relation and excerpt comes from a Go resolver.",
		Query: `{
  post(slug: "hello-from-laravel-go") {
    title
    locale
    excerpt
    category { name slug }
  }
}`,
	},
	{
		Title:       "Variables and a filter",
		Description: "Turkish posts only: the locale argument has an @eq directive, and its value comes from the variables.",
		Query: `query TurkishPosts($locale: String) {
  posts(locale: $locale, orderBy: [{column: ID, order: ASC}]) {
    id
    title
  }
}`,
		Variables: map[string]any{"locale": "tr"},
	},
	{
		Title:       "Users and a count",
		Description: "Several root fields in one request: users is @all, postCount is @count.",
		Query: `{
  postCount
  users { id name email }
}`,
	},
}

// Show runs the examples and renders them with the schema.
func Show(r *web.Request) *web.Response {
	pkg := lighthouse.From(r)
	page := Page{
		Endpoint: pkg.Endpoint(),
		Group:    pkg.Config().RouteGroup,
		Schema:   string(graphqlschema.SDL),
	}
	for _, e := range examples {
		run, err := Run(r, e)
		if err != nil {
			return web.Fail(err)
		}
		page.Examples = append(page.Examples, run)
	}

	return web.View("graphql", page)
}

// Run sends the example as a POST with a JSON body to the package's own
// handler, the one the endpoint uses, and fills Result and Curl.
func Run(r *web.Request, e Example) (Example, error) {
	payload := map[string]any{"query": e.Query}
	if e.Variables != nil {
		payload["variables"] = e.Variables
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return e, err
	}
	endpoint := lighthouse.From(r).Endpoint()
	req, err := http.NewRequestWithContext(r, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return e, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	res := lighthouse.From(r).Handler()(r.WithHTTP(req))
	var pretty bytes.Buffer
	if json.Indent(&pretty, res.Body, "", "  ") != nil {
		pretty.Reset()
		pretty.Write(res.Body)
	}
	e.Result = pretty.String()
	e.Curl = Curl(r.Root()+endpoint, body)

	return e, nil
}

// Curl returns a command line that sends body to url.
func Curl(url string, body []byte) string {
	quoted := strings.ReplaceAll(string(body), "'", `'\''`)

	return "curl -s -X POST " + url + " \\\n  -H 'Content-Type: application/json' \\\n  -d '" + quoted + "'"
}
