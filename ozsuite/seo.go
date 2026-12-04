package ozsuite

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"go.laravel.com/web"
)

// Search and sharing: the canonical host, the indexing rules, the head tags,
// the structured data of the home page and the sitemap and llms.txt files.
// Only the public demo is indexed; see publicGuard.

const (
	// SiteName is the name of the site in the share tags and the structured data.
	SiteName = "OzSuite for Laravel Go"
	// RepoURL is the demo's repository.
	RepoURL = "https://github.com/ozkanozcan/ozsuite-go-demo"
	// AuthorName, AuthorURL and AuthorGitHub describe the author.
	AuthorName   = "Özkan Özcan"
	AuthorURL    = "https://ozkanozcan.com"
	AuthorGitHub = "https://github.com/ozkanozcan"

	// ImagePath is the share image, 1200 by 630 pixels.
	ImagePath   = "/img/og.jpg"
	ImageWidth  = 1200
	ImageHeight = 630
	ImageAlt    = "OzSuite for Laravel Go: a live demo of the OzSuite packages"

	// DefaultDescription is the description of the pages that are not indexed.
	DefaultDescription = "A showcase application for the OzSuite community packages for Laravel Go."
)

// startDate is the lastmod of the sitemap: the day the process started.
var startDate = time.Now().UTC().Format("2006-01-02")

// HomeDescription is the meta description of the home page.
func HomeDescription() string {
	return fmt.Sprintf("One live Laravel Go application that installs all %d OzSuite packages and shows each of them at work: forms, "+
		"validation, GraphQL, payments and more.", len(Catalog))
}

// HomeTitle is the title of the home page.
func HomeTitle() string {
	return fmt.Sprintf("OzSuite for Laravel Go: %d packages in one live demo", len(Catalog))
}

// canonicalBase returns the canonical base URL without a trailing slash: in
// the public demo the first host of DEMO_HOSTS, otherwise APP_URL.
func canonicalBase(public bool, appURL string, hosts []string) string {
	if public && len(hosts) > 0 {
		if host := strings.ToLower(strings.TrimSpace(hosts[0])); host != "" && !strings.Contains(host, "*") {
			return "https://" + host
		}
	}

	return strings.TrimRight(appURL, "/")
}

// BaseURL is the canonical base URL of the site, such as
// "https://godemo.ozkanozcan.com".
func (d *Demo) BaseURL() string { return d.base }

// CanonicalHost is the host part of BaseURL, lower case and without a port.
func (d *Demo) CanonicalHost() string {
	u, err := url.Parse(d.base)
	if err != nil {
		return ""
	}

	return strings.ToLower(u.Hostname())
}

// Indexable reports whether path is the home page or a page of the top
// navigation.
func Indexable(path string) bool {
	return path == "/" || slices.ContainsFunc(Pages(), func(p Page) bool { return p.Path == path })
}

// description returns the meta description of path.
func description(path string) string {
	if path == "/" {
		return HomeDescription()
	}
	for _, p := range Pages() {
		if p.Path == path {
			return p.Description
		}
	}

	return DefaultDescription
}

// noIndex reports whether the public demo marks the response noindex: the
// request is on another host than the canonical one, or it is not a plain
// successful read of an indexable page.
func (d *Demo) noIndex(r *web.Request, res *web.Response) bool {
	if strings.ToLower(r.Hostname()) != d.CanonicalHost() {
		return true
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return true
	}

	return res == nil || (res.Status != 0 && res.Status != http.StatusOK) || !Indexable(r.URL.Path)
}

// Meta is what the layout needs for the head tags of one page.
type Meta struct {
	Canonical   string
	Description string
	Image       string
	ImageWidth  int
	ImageHeight int
	ImageAlt    string
	SiteName    string
}

func demoOf(ctx context.Context) (d *Demo) {
	defer func() {
		if recover() != nil {
			d = nil
		}
	}()

	return DemoFrom(ctx)
}

// MetaFor returns the head tags of the page at path, a value that the
// SharePath middleware shared with the view.
func MetaFor(ctx context.Context, path any) Meta {
	p, _ := path.(string)
	base := ""
	if d := demoOf(ctx); d != nil {
		base = d.BaseURL()
	}

	return Meta{
		Canonical:   base + p,
		Description: description(p),
		Image:       base + ImagePath,
		ImageWidth:  ImageWidth,
		ImageHeight: ImageHeight,
		ImageAlt:    ImageAlt,
		SiteName:    SiteName,
	}
}

// HomeJSONLD returns the structured data of the home page as a JSON-LD
// script. It is data, not a script: the CSP does not run it. json.Marshal
// escapes <, > and & so a value cannot close the element.
func HomeJSONLD(ctx context.Context) template.HTML {
	base := ""
	if d := demoOf(ctx); d != nil {
		base = d.BaseURL()
	}
	person := base + "/#author"
	graph := map[string]any{
		"@context": "https://schema.org",
		"@graph": []map[string]any{
			{"@type": "WebSite", "@id": base + "/#website", "name": SiteName, "url": base + "/"},
			{"@type": "Person", "@id": person, "name": AuthorName, "url": AuthorURL, "sameAs": []string{AuthorGitHub}},
			{
				"@type":               "SoftwareSourceCode",
				"name":                SiteName + " demo",
				"description":         HomeDescription(),
				"codeRepository":      RepoURL,
				"programmingLanguage": "Go",
				"license":             "https://opensource.org/licenses/MIT",
				"author":              map[string]any{"@id": person},
			},
		},
	}
	body, err := json.Marshal(graph)
	if err != nil {
		return ""
	}

	return template.HTML(`<script type="application/ld+json">` + string(body) + `</script>`)
}

// robots answers /robots.txt: crawlers may read everything but the GraphQL
// endpoint on the canonical host, and nothing on any other host.
func (d *Demo) robots(graphQL string) web.Handler {
	return func(r *web.Request) *web.Response {
		if strings.ToLower(r.Hostname()) != d.CanonicalHost() {
			return web.Text("User-agent: *\nDisallow: /\n")
		}
		// The endpoint only, not /graphql-examples: "$" ends the match and
		// "?" covers a query string.
		return web.Text("User-agent: *\nAllow: /\nDisallow: " + graphQL + "$\nDisallow: " + graphQL + "?\n\nSitemap: " +
			d.BaseURL() + "/sitemap.xml\n")
	}
}

// sitemap answers /sitemap.xml with the home page and every indexable page.
func (d *Demo) sitemap(*web.Request) *web.Response {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, path := range slices.Concat([]string{"/"}, pagePaths()) {
		b.WriteString("  <url><loc>" + xmlEscape(d.BaseURL()+path) + "</loc><lastmod>" + startDate + "</lastmod></url>\n")
	}
	b.WriteString("</urlset>\n")

	res := web.Text(b.String())
	res.Header.Set("Content-Type", "application/xml; charset=utf-8")

	return res
}

// llms answers /llms.txt, the summary for language models (llmstxt.org).
func (d *Demo) llms(*web.Request) *web.Response {
	var b strings.Builder
	b.WriteString("# " + SiteName + "\n\n")
	b.WriteString("> " + HomeDescription() + " The packages are open source and the demo runs with nothing sent to any provider.\n\n")
	b.WriteString("## Pages\n\n")
	b.WriteString("- [Home](" + d.BaseURL() + "/): " + HomeDescription() + "\n")
	for _, p := range Pages() {
		b.WriteString("- [" + p.Title + "](" + d.BaseURL() + p.Path + "): " + p.Description + "\n")
	}
	b.WriteString("\n## Source\n\n")
	b.WriteString("- [GitHub repository](" + RepoURL + "): the source of this demo\n")
	b.WriteString("- [" + AuthorName + "](" + AuthorURL + "): the author's site\n")

	return web.Text(b.String())
}

func pagePaths() []string {
	pages := Pages()
	paths := make([]string, len(pages))
	for i, p := range pages {
		paths[i] = p.Path
	}

	return paths
}

func xmlEscape(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))

	return b.String()
}
