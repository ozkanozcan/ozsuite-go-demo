package validation

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/purifier"

	"github.com/ozkanozcan/ozsuite-go-demo/ozsuite"
)

// profiles are the purifier profiles that are always registered.
var profiles = []string{
	purifier.DefaultProfile,
	purifier.StrictProfile,
	purifier.CommentProfile,
	purifier.RichTextProfile,
	purifier.TextProfile,
}

// purifyPanel is the state of the purifier form.
type purifyPanel struct {
	Profiles []string
	Result   *purifyResult
}

type purifyResult struct {
	Profile string
	Before  string
	After   string
	Name    string
}

type purifyForm struct {
	HTML    string `json:"html"`
	Profile string `json:"profile"`
	Name    string `json:"display_name"`
}

// Rules implements validation.Validatable.
func (f *purifyForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.HTML, rule.Required, rule.Max(5000)),
		rule.Field(&f.Profile, rule.Required, rule.In(profiles...)),
		rule.Field(&f.Name, ozsuite.OnPublic(rule.Max(100)), purifier.NoHTML{}),
	)
}

// Purify cleans the submitted HTML with a profile. The page prints it before
// and after, and renders the clean result with the purify view function.
func Purify(r *web.Request) *web.Response {
	form, err := r.Validate[purifyForm]()
	if err != nil {
		return web.Fail(err)
	}

	after, err := purifier.CleanWith(r, form.HTML, form.Profile)
	if err != nil {
		return web.Fail(err)
	}

	view := newPage(r)
	view.Purify.Result = &purifyResult{Profile: form.Profile, Before: form.HTML, After: after, Name: form.Name}

	return web.View("validation", view)
}
