package ozsuite

import (
	"context"
	"log/slog"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/web"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/breadcrumbs"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/fastexcel"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/logviewer"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/migrationgen"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/redirects"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/seedgen"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/trend"

	"github.com/ozkanozcan/ozsuite-go-demo/models"
)

// adminEmail is the one account that may open the log viewer outside the
// local and testing environments.
const adminEmail = "admin@example.com"

// Redirects is the service of the Redirects page: the missing URLs the
// redirects package recorded. The rules live in the package's own source,
// see redirects.Package.Source.
type Redirects struct {
	Missing *redirects.MemoryRecorder
}

// Register makes the service reachable with RedirectsFrom.
func (s *Redirects) Register(app *laravel.Registrar) error {
	app.Services(s)

	return nil
}

// RedirectsFrom returns the Redirects service of the application ctx carries.
func RedirectsFrom(ctx context.Context) *Redirects { return laravel.ServicesOf[*Redirects](ctx) }

// dataPackages returns the packages of the Insights, Excel, Developer and Redirects pages, configured for the demo.
func dataPackages(d *Demo) []laravel.Package {
	missing := redirects.NewMemoryRecorder(200)

	return []laravel.Package{
		trend.New(),
		fastexcel.New(),
		seedgen.New(),
		migrationgen.New(),
		guardedLogViewer{demo: d},
		redirects.New(func(c *redirects.Config) {
			c.Rules = demoRules
			c.Recorder = missing
			c.Logger = slog.New(defaultLogger{})
		}),
		&Redirects{Missing: missing},
	}
}

// demoRules are the redirect rules the demo starts with: an exact one and one
// with a parameter.
var demoRules = []redirects.Rule{
	{From: "/old-post", To: "/posts", Code: 301, Note: "A moved page."},
	{From: "/old-blog/{slug}", To: "/posts?from={slug}", Code: 302, Note: "A pattern rule: the slug is copied into the target."},
}

// ResetRedirects removes the rules visitors added and puts the demo rules
// back as they were.
func ResetRedirects(ctx context.Context) {
	memory, ok := laravel.ServicesOf[*redirects.Package](ctx).Source().(*redirects.MemorySource)
	if !ok {
		return
	}
	for _, r := range memory.Rules() {
		memory.Delete(r.From)
	}
	for _, r := range demoRules {
		_ = memory.Set(r)
	}
}

// guardedLogViewer installs the log viewer. The viewer is on in the local and
// testing environments only; with LOGVIEWER_ENABLED=true elsewhere the package
// refuses to start unless its routes have a middleware, so this adds one that
// lets only the admin account in.
type guardedLogViewer struct {
	// demo turns the viewer off in the public demo: its routes would show and
	// delete the logs, which hold the requests of other visitors.
	demo *Demo
}

// Register installs the log viewer, guarded when the environment is not a
// development one.
func (g guardedLogViewer) Register(app *laravel.Registrar) error {
	env := app.Config().App.Env
	development := env == config.Local || env == config.Testing

	return logviewer.New(func(c *logviewer.Config) {
		if g.demo.Public() {
			c.Enabled = false
		}
		if c.Enabled && !development {
			c.Middleware = append(c.Middleware, logviewer.Authorize(isAdmin))
		}
	}).Register(app)
}

func isAdmin(r *web.Request) bool {
	user := r.User[models.User]()

	return user != nil && user.Email == adminEmail
}

// defaultLogger is a slog handler that writes to whatever slog.Default is when
// a line is logged. The framework installs its logger as the default only
// after the packages registered, so a package that took slog.Default at
// registration would keep logging to the bootstrap logger.
type defaultLogger struct{ attrs []slog.Attr }

func (defaultLogger) Enabled(ctx context.Context, l slog.Level) bool {
	return slog.Default().Handler().Enabled(ctx, l)
}

func (h defaultLogger) Handle(ctx context.Context, r slog.Record) error {
	r.AddAttrs(h.attrs...)

	return slog.Default().Handler().Handle(ctx, r)
}

func (h defaultLogger) WithAttrs(attrs []slog.Attr) slog.Handler {
	return defaultLogger{attrs: append(append([]slog.Attr{}, h.attrs...), attrs...)}
}

// WithGroup ignores the group: the redirects package does not use groups.
func (h defaultLogger) WithGroup(string) slog.Handler { return h }

// dataCrumbs defines the breadcrumbs of the Insights, Excel, Developer and Redirects routes below the page
// trails that crumbs.go defines.
func dataCrumbs(*breadcrumbs.Registry) error { return nil }
