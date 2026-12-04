package validation

import (
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/disposableemail"

	"github.com/ozkanozcan/ozsuite-go-demo/ozsuite"
)

// emailPanel is the state of the disposable email form.
type emailPanel struct {
	// Domains is the size of the disposable domain list in use.
	Domains  int
	Accepted string
}

type emailForm struct {
	Email string `json:"email"`
}

// Rules implements validation.Validatable.
func (f *emailForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, ozsuite.OnPublic(rule.Max(254)), rule.Email, disposableemail.Indisposable{}),
	)
}

// Email rejects addresses of disposable providers such as mailinator.com.
func Email(r *web.Request) *web.Response {
	form, err := r.Validate[emailForm]()
	if err != nil {
		return web.Fail(err)
	}

	view := newPage(r)
	view.Email.Accepted = strings.TrimSpace(form.Email)

	return web.View("validation", view)
}
