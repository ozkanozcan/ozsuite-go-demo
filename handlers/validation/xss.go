package validation

import (
	"go.laravel.com/web"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/xssprotection"

	"github.com/ozkanozcan/ozsuite-go-demo/ozsuite"
)

// xssSample is a comment with a script in it.
const xssSample = `Nice post! <script>alert(document.cookie)</script> <img src=x onerror=alert(1)>`

// xssPanel is the state of the xssprotection form.
type xssPanel struct {
	Sample string
	Result *xssResult
}

type xssResult struct {
	// Protected is true when the route has the xssprotection middleware.
	Protected bool
	// Received is the comment as the handler read it.
	Received string
	// Cleaned and Malicious are what xssprotection.Clean makes of it, shown on
	// the route without the middleware to tell what the middleware would do.
	Cleaned   string
	Malicious bool
}

// XSS answers with the comment as the handler received it. The same handler
// serves two routes: /validation/xss has the xssprotection middleware,
// /validation/xss-off has not, so the page can tell them apart.
func XSS(r *web.Request) *web.Response {
	// No Validate here: the middleware turns a malicious value into nil, and a
	// Required rule would then send the visitor back with an error instead of
	// showing what the middleware did.
	var form struct {
		Comment string `json:"comment"`
	}
	if err := r.BindInto(&form); err != nil {
		return web.Fail(err)
	}
	if res := ozsuite.TooLong(r, 2000, map[string]string{"comment": form.Comment}); res != nil {
		return res
	}

	result := &xssResult{Protected: r.RouteIs("validation.xss"), Received: form.Comment}
	result.Cleaned, result.Malicious = xssprotection.Clean(r, form.Comment)

	view := newPage(r)
	view.XSS.Result = result

	return web.View("validation", view)
}
