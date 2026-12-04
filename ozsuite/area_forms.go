package ozsuite

import (
	laravel "go.laravel.com"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/barcode"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/breadcrumbs"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/captcha"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/disposableemail"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/holidays"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/purifier"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/qrcode"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/turkiye"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/xssprotection"
)

// formsPackages returns the packages of the Address, Validation, Codes and Calendar pages, configured for the demo.
func formsPackages(d *Demo) []laravel.Package {
	return []laravel.Package{
		turkiye.New(),
		captcha.New(d.captcha),
		captcha.NewImage(),
		disposableemail.New(d.publicDisposableEmail),
		purifier.New(),
		xssprotection.New(),
		qrcode.New(),
		barcode.New(),
		turkiyeHolidays{},
	}
}

// formsCrumbs defines the breadcrumbs of the Address, Validation, Codes and Calendar routes below the page
// trails that crumbs.go defines.
func formsCrumbs(*breadcrumbs.Registry) error { return nil }

// Cloudflare's documented Turnstile test keys: the widget always passes and
// siteverify always succeeds. Without real keys the siteverify call goes to the
// dry-run recorder, which answers like Cloudflare does for these keys.
const (
	TurnstileTestSiteKey = "1x00000000000000000000AA"
	TurnstileTestSecret  = "1x0000000000000000000000000000000AA"
)

func (d *Demo) captcha(c *captcha.Config) {
	live := c.SiteKey != "" && c.Secret != ""
	if url, ok := d.dryRun("captcha", live); ok {
		c.Driver = "turnstile"
		c.SiteKey = TurnstileTestSiteKey
		c.Secret = TurnstileTestSecret
		c.VerifyURL = url + "/siteverify"
	}
}

// turkiyeHolidays installs the holidays package with the Turkish calendar,
// unless HOLIDAYS_COUNTRY names another country. The package itself defaults to
// the United States.
type turkiyeHolidays struct{}

// Register implements laravel.Package.
func (turkiyeHolidays) Register(app *laravel.Registrar) error {
	country := app.Env().String("HOLIDAYS_COUNTRY", "TR")

	return holidays.New(func(c *holidays.Config) { c.Country = country }).Register(app)
}
