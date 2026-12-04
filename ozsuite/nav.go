package ozsuite

import (
	"context"
	"html/template"
	"strings"

	"go.laravel.com/view"
	"go.laravel.com/web"
)

// SharePath is a web middleware that shares the request path with every
// view, so the layout can mark the current page in the navigation.
func SharePath(r *web.Request, next web.Next) *web.Response {
	return next(view.Share(r, "path", r.URL.Path))
}

// ViewFuncs are the demo's own view functions.
func ViewFuncs(ctx context.Context) template.FuncMap {
	return template.FuncMap{
		// demoPublic reports whether this is the public demo, for its banner
		// and for the pages that would send to a provider.
		"demoPublic":     func() bool { return IsPublic(ctx) },
		"demoCTA":        func() bool { return ShowsCTA(ctx) },
		"analyticsToken": func() string { return AnalyticsToken(ctx) },
		"publicBanner":   func() string { return PublicBanner },
		"assetVersion":   AssetVersion,
		"demoNav":        func() []PageGroup { return PageGroups },
		"pathActive":     PathActive,
		"seo":            func(path any) Meta { return MetaFor(ctx, path) },
		"homeJsonLd":     func() template.HTML { return HomeJSONLD(ctx) },
		"navActive": func(current any, g PageGroup) bool {
			for _, p := range g.Pages {
				if PathActive(current, p.Path) {
					return true
				}
			}

			return false
		},
	}
}

// PathActive reports whether the current path is page or below it. The /en
// and /tr prefixes of the localized blog count as the blog.
func PathActive(current any, page string) bool {
	path, _ := current.(string)
	for _, prefix := range []string{"/en/", "/tr/"} {
		if strings.HasPrefix(path, prefix) {
			path = path[len(prefix)-1:]
		}
	}

	return path == page || strings.HasPrefix(path, page+"/")
}
