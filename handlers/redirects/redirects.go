// Package redirects shows the redirects package: the rules, the log of the
// URLs that were missing and a form that adds a rule while the app runs.
package redirects

import (
	"errors"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/redirects"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/ozsuite"
)

type page struct {
	Rules   []ruleRow
	Missing []missingRow
}

type missingRow struct {
	Path     string
	Hits     int64
	LastSeen time.Time
}

type ruleRow struct {
	redirects.Rule
	Hits int64
}

// RuleForm is the form that adds a rule.
type RuleForm struct {
	From string `json:"from"`
	To   string `json:"to"`
	Code int    `json:"code"`
}

// Rules requires a path as From, a path on this site as To (the package would
// also take another site's URL, which a public form must not offer) and one of
// the redirect codes.
func (f *RuleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.From, rule.Required, rule.Max(200)),
		rule.Field(&f.To, rule.Required, rule.Max(500), rule.Regex(`^/([^/].*)?$`)),
		rule.Field(&f.Code, rule.Required, rule.In(301, 302, 307, 308)),
	)
}

// Show lists the rules with their hits and the missing URLs, most requested first.
func Show(r *web.Request) *web.Response {
	source, err := source(r)
	if err != nil {
		return web.Fail(err)
	}

	p := page{}
	for _, m := range ozsuite.RedirectsFrom(r).Missing.List() {
		p.Missing = append(p.Missing, missingRow{Path: m.Path, Hits: m.HitCount, LastSeen: m.LastSeen})
	}
	for _, rl := range source.Rules() {
		p.Rules = append(p.Rules, ruleRow{Rule: rl, Hits: source.Hits(rl.From)})
	}

	return web.View("admin.redirects", p)
}

// Store adds a rule, after the package validated it and checked that it does
// not create a redirect loop.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[RuleForm]()
	if err != nil {
		return web.Fail(err)
	}
	source, err := source(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := redirects.ValidateRule(form.From, form.To, form.Code); err != nil {
		return web.Back().WithInput().WithError("to", err.Error())
	}
	if err := redirects.FindLoop(r, source, form.From, form.To); err != nil {
		return web.Back().WithInput().WithError("to", err.Error())
	}
	if err := source.Set(redirects.Rule{From: form.From, To: form.To, Code: form.Code, Note: "Added at runtime."}); err != nil {
		return web.Back().WithInput().WithError("from", err.Error())
	}

	return web.Redirect("/admin/redirects").With("status", "Rule added: "+form.From+" -> "+form.To)
}

// source returns the in-memory rule source of the package.
func source(r *web.Request) (*redirects.MemorySource, error) {
	pkg := laravel.ServicesOf[*redirects.Package](r)
	memory, ok := pkg.Source().(*redirects.MemorySource)
	if !ok {
		return nil, errors.New("the redirect rules are not kept in memory")
	}

	return memory, nil
}
