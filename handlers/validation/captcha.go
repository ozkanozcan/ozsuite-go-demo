package validation

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/ozkanozcan/ozsuite-go-demo/ozsuite"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/captcha"
)

// imageCaptchaForm carries the text the visitor read from the captcha image.
type imageCaptchaForm struct {
	Captcha string `json:"captcha"`
}

// Rules implements validation.Validatable.
func (f *imageCaptchaForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Captcha, ozsuite.OnPublic(rule.Max(32)), captcha.ImageRule{}))
}

// ImageCaptcha checks the answer against the image the session holds. The
// image itself comes from the package's own route, /captcha/default.
func ImageCaptcha(r *web.Request) *web.Response {
	if _, err := r.Validate[imageCaptchaForm](); err != nil {
		return web.Fail(err)
	}

	view := newPage(r)
	view.ImageCaptchaOK = true

	return web.View("validation", view)
}

// turnstileForm carries the token Cloudflare's widget puts in the form.
type turnstileForm struct {
	Token string `json:"cf-turnstile-response"`
}

// Rules implements validation.Validatable.
func (f *turnstileForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Token, ozsuite.OnPublic(rule.Max(2048)), captcha.Rule{}))
}

// Turnstile verifies the token server side. Without real keys the siteverify
// call goes to the dry-run recorder, whose request the page then shows.
func Turnstile(r *web.Request) *web.Response {
	if _, err := r.Validate[turnstileForm](); err != nil {
		return web.Fail(err)
	}

	view := newPage(r)
	view.Turnstile.Passed = true
	if !view.Turnstile.Live {
		if exchange, ok := ozsuite.DemoFrom(r).Recorder.Last("captcha"); ok {
			view.Turnstile.Exchange = &exchange
		}
	}

	return web.View("validation", view)
}
