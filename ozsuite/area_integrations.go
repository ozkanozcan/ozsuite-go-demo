package ozsuite

import (
	laravel "go.laravel.com"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/breadcrumbs"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/geocoder"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/iletimerkezi"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/mollie"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/mutlucell"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/netgsm"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/openai"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/paypal"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/sendgrid"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/telegram"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/twilio"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/webpush"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/whatsapp"
)

// integrationsPackages returns the packages of the Payments and APIs, Notifications and Web Push pages, configured for the demo.
func integrationsPackages(d *Demo) []laravel.Package {
	return []laravel.Package{
		mollie.New(d.mollie),
		paypal.New(d.paypal),
		openai.New(d.openai),
		geocoder.New(d.geocoder),
		telegram.New(d.telegram),
		whatsapp.New(d.whatsapp),
		twilio.New(d.twilio),
		netgsm.New(d.netgsm),
		iletimerkezi.New(d.iletimerkezi),
		mutlucell.New(d.mutlucell),
		sendgrid.New(d.sendgrid),
		webpush.New(),
		pushResultsPackage{},
	}
}

// integrationsCrumbs defines the breadcrumbs of the Payments and APIs and Notifications routes below the page
// trails that crumbs.go defines.
func integrationsCrumbs(*breadcrumbs.Registry) error { return nil }
