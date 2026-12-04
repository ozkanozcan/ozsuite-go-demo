// Package validation shows the validation and input-cleaning packages of the
// demo: image captcha, Turnstile, disposable email, purifier and xssprotection.
// Every form posts to its own route; a failed form redirects back with its
// errors and a passed one answers with the same page and its result.
package validation

import (
	"go.laravel.com/web"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/captcha"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/disposableemail"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/ozsuite"
)

// page is the data of the validation view. A result is set only on the page
// that answers the form it belongs to.
type page struct {
	Turnstile turnstile
	Email     emailPanel
	Purify    purifyPanel
	XSS       xssPanel

	ImageCaptchaOK bool
}

// turnstile is the state of the remote captcha form.
type turnstile struct {
	// Live is true when real CAPTCHA_SITE_KEY and CAPTCHA_SECRET are set. The
	// Cloudflare widget then loads; otherwise a test token field takes its place.
	Live      bool
	TestToken string
	Driver    string
	SiteKey   string
	// Exchange is the siteverify request the dry-run recorder received.
	Exchange *ozsuite.Exchange
	Passed   bool
}

// testToken is the dummy token of Cloudflare's Turnstile documentation.
const testToken = "XXXX.DUMMY.TOKEN.XXXX"

// Show renders the page with every form empty.
func Show(r *web.Request) *web.Response {
	return web.View("validation", newPage(r))
}

func newPage(r *web.Request) page {
	demo := ozsuite.DemoFrom(r)

	return page{
		Turnstile: turnstile{
			Live:      demo.Live("captcha"),
			TestToken: testToken,
			Driver:    string(captcha.From(r).Driver()),
			SiteKey:   captcha.From(r).Config().SiteKey,
		},
		Email:  emailPanel{Domains: disposableemail.From(r).Len()},
		Purify: purifyPanel{Profiles: profiles},
		XSS:    xssPanel{Sample: xssSample},
	}
}
