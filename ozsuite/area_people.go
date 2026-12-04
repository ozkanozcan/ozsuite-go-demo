package ozsuite

import (
	laravel "go.laravel.com"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/agent"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/avatar"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/bouncer"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/breadcrumbs"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/browserdetect"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/cloudflare"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/geoip"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/laratrust"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/lighthouse"
)

// peoplePackages returns the packages of the Visitor, Access and GraphQL pages, configured for the demo.
func peoplePackages(d *Demo) []laravel.Package {
	return []laravel.Package{
		agent.New(),
		browserdetect.New(),
		cloudflare.New(),
		geoip.New(),
		avatar.New(),
		bouncer.New(func(c *bouncer.Config) { c.Tables = bouncer.PrefixedTables("bouncer_") }),
		laratrust.New(),
		lighthouse.New(),
	}
}

// peopleCrumbs defines the breadcrumbs of the Visitor, Access and GraphQL routes below the page
// trails that crumbs.go defines.
func peopleCrumbs(*breadcrumbs.Registry) error { return nil }
