package ozsuite

import "github.com/ozkanozcan/ozsuite-go/laravelgo/breadcrumbs"

// defineCrumbs defines a breadcrumb per demo page (Home / Page), bound to the
// page's path, then the deeper trails of each area.
func defineCrumbs(r *breadcrumbs.Registry) error {
	if err := r.Define("home", func(b *breadcrumbs.Builder, _ breadcrumbs.Params) {
		b.Push("Home", "/")
	}); err != nil {
		return err
	}
	r.Bind("/", "home")

	for _, page := range Pages() {
		name := "page:" + page.Path
		if err := r.Define(name, func(b *breadcrumbs.Builder, _ breadcrumbs.Params) {
			b.Parent("home").Push(page.Title, page.Path)
		}); err != nil {
			return err
		}
		r.Bind(page.Path, name)
	}

	for _, define := range []func(*breadcrumbs.Registry) error{
		formsCrumbs, blogCrumbs, dataCrumbs, peopleCrumbs, integrationsCrumbs,
	} {
		if err := define(r); err != nil {
			return err
		}
	}

	return nil
}
