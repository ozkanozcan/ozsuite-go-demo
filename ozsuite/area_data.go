package ozsuite

import (
	laravel "go.laravel.com"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/breadcrumbs"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/fastexcel"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/logviewer"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/migrationgen"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/redirects"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/seedgen"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/trend"
)

// dataPackages returns the packages of the Insights, Excel, Developer and Redirects pages, configured for the demo.
func dataPackages(d *Demo) []laravel.Package {
	return []laravel.Package{
		trend.New(),
		fastexcel.New(),
		seedgen.New(),
		migrationgen.New(),
		logviewer.New(),
		redirects.New(),
	}
}

// dataCrumbs defines the breadcrumbs of the Insights, Excel, Developer and Redirects routes below the page
// trails that crumbs.go defines.
func dataCrumbs(*breadcrumbs.Registry) error { return nil }
