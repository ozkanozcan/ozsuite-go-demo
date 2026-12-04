package ozsuite

import (
	laravel "go.laravel.com"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/breadcrumbs"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/columnsortable"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/crosssearch"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/hashids"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/localization"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/modelfilter"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/nestedset"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/querycache"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/revisionable"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/slug"
)

// blogPackages returns the packages of the Blog pages, configured for the demo.
func blogPackages(d *Demo) []laravel.Package {
	return []laravel.Package{
		slug.New(),
		hashids.New(),
		columnsortable.New(),
		modelfilter.New(),
		querycache.New(),
		revisionable.New(),
		crosssearch.New(),
		nestedset.New(),
		localization.New(),
	}
}

// blogCrumbs defines the breadcrumbs of the Blog routes below the page
// trails that crumbs.go defines.
func blogCrumbs(*breadcrumbs.Registry) error { return nil }
