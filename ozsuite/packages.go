// Package ozsuite installs the OzSuite packages of the demo, holds the catalog
// of the home page and the demo defaults that let the application start
// without any credentials.
package ozsuite

import (
	laravel "go.laravel.com"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/breadcrumbs"
)

// Install returns every OzSuite package of the application, grouped by the
// pages that show them. logfake is not listed: it replaces the logger, so
// only the tests install it.
func Install() []laravel.Package {
	demo := &Demo{Recorder: NewRecorder(), live: map[string]bool{}}

	packages := []laravel.Package{demo, breadcrumbs.New(defineCrumbs)}
	packages = append(packages, formsPackages(demo)...)
	packages = append(packages, blogPackages(demo)...)
	packages = append(packages, dataPackages(demo)...)
	packages = append(packages, peoplePackages(demo)...)
	packages = append(packages, integrationsPackages(demo)...)

	return packages
}
