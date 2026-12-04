package ozsuite

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	laravel "go.laravel.com"
	"go.laravel.com/middleware"
	"go.laravel.com/rate"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"go.laravel.com/config"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/cloudflare"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/disposableemail"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/geoip"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/lighthouse"
)

// The public demo (DEMO_PUBLIC=true) is the application as strangers reach
// it on the internet. On top of the local behavior it
//
//   - runs every provider against the dry-run recorder, whatever the
//     environment holds, and keeps the GeoIP lookups on the embedded database;
//   - turns off the log viewer and the scheduled list and range downloads;
//   - caps the size of request bodies, uploads, query strings and GraphQL
//     queries, and the inputs and rows of the forms (see OnPublic);
//   - rate limits every state-changing request, the expensive GET routes and
//     all requests together;
//   - adds noindex and security headers to every response and a robots.txt
//     that disallows everything;
//   - resets the database and the in-memory demo state every ResetEvery.

// PublicBanner is the notice every page shows in the public demo.
const PublicBanner = "Public demo: nothing is sent to any provider and the data resets regularly."

// Limits of the public demo.
const (
	// MaxBody is the largest form or JSON body.
	MaxBody = 64 << 10
	// MaxUpload is the largest multipart body: a 1 MB spreadsheet and the form.
	MaxUpload = 1<<20 + 16<<10
	// MaxGraphQLBody is the largest GraphQL request.
	MaxGraphQLBody = 16 << 10
	// MaxQuery is the longest query string.
	MaxQuery = 2048
	// MaxFields is the most fields one request may send.
	MaxFields = 64

	// MaxGraphQLDepth and MaxGraphQLComplexity bound one GraphQL query. The
	// standard introspection query stays under both.
	MaxGraphQLDepth      = 12
	MaxGraphQLComplexity = 500
	// MaxGraphQLPage is the largest page a paginated field returns.
	MaxGraphQLPage = 50

	// ResetEvery is how often the data is reset while the server runs.
	ResetEvery = 6 * time.Hour
)

// Rate limits of the public demo, per client. Writes are every request that is
// not GET, HEAD or OPTIONS. Heavy reads render images or files or run the
// generators and GraphQL. Every request also counts against All.
const (
	WritesPerMinute = 10
	HeavyPerMinute  = 30
	AllPerMinute    = 300
)

var (
	WriteLimits = []rate.Limit{rate.PerMinute(WritesPerMinute), rate.PerHour(120)}
	HeavyLimits = []rate.Limit{rate.PerMinute(HeavyPerMinute), rate.PerHour(600)}
	AllLimits   = []rate.Limit{rate.PerMinute(AllPerMinute)}
)

// heavyPaths are the GET routes whose answer costs real work: images, files,
// the generators and GraphQL. A path matches itself and what is below it.
var heavyPaths = []string{
	"/codes/qr.svg", "/codes/qr.png", "/codes/barcode.svg", "/codes/barcode.png",
	"/visitor/avatar.svg", "/visitor/avatar.png",
	"/captcha",
	"/excel/export",
	"/graphql", "/graphql-examples",
	"/developer",
	"/insights",
}

// Public reports whether the application is the public demo.
func (d *Demo) Public() bool { return d.public }

// IsPublic reports whether the application ctx carries is the public demo.
// Without an application it reports false.
func IsPublic(ctx context.Context) (public bool) {
	defer func() {
		if recover() != nil {
			public = false
		}
	}()

	return DemoFrom(ctx).Public()
}

// registerPublic installs the protections of the public demo.
func (d *Demo) registerPublic(app *laravel.Registrar) {
	app.Middleware(func(m *laravel.Middleware) {
		// Fly's proxy is the only way in and sets X-Forwarded-Proto, so the
		// scheme and the generated URLs are right. The rate limits do not
		// count by r.IP(): see clientIP.
		m.Proxies = []string{"*"}
		m.Global.Prepend(publicGuard{graphQL: app.Env().String("LIGHTHOUSE_ROUTE_URI", "/graphql")})
	})
	app.Web(func(route *routing.Router, _ *config.Config) {
		route.Get("/robots.txt", robots)
	})
	app.Ticks(laravel.Tick{
		Name:  "ozsuite-public-demo-reset",
		Every: ResetEvery,
		When:  func(host laravel.Host) bool { return host.IsServer() },
		Run:   Reset,
	})
}

func robots(*web.Request) *web.Response {
	return web.Text("User-agent: *\nDisallow: /\n")
}

// publicGuard is the global middleware of the public demo. It runs first, so
// its headers reach every response, the 429 and 413 answers included.
type publicGuard struct {
	graphQL string
}

func (g publicGuard) Handle(r *web.Request, next web.Next) *web.Response {
	res := g.guard(r, next)
	securityHeaders(r, res)

	return res
}

func (g publicGuard) guard(r *web.Request, next web.Next) *web.Response {
	if len(r.URL.RawQuery) > MaxQuery {
		return web.Abortf(http.StatusRequestURITooLong, "The query string is too long for the public demo.")
	}

	graphQL := r.URL.Path == g.graphQL
	limit := int64(MaxBody)
	if graphQL {
		limit = MaxGraphQLBody
	}
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
		limit = MaxUpload
	}
	if r.ContentLength > limit {
		return web.Abortf(http.StatusRequestEntityTooLarge, "The request is too large for the public demo.")
	}
	// The GraphQL handler reads the body itself, past the framework's limits.
	r.Body = http.MaxBytesReader(nil, r.Body, limit)
	r.SetLimits(web.Limits{Body: MaxBody, Uploads: MaxUpload, Fields: MaxFields, Files: 1})

	key := clientIP(r)
	throttles := []middleware.Throttle{throttle("public-all", key, AllLimits)}
	switch {
	case !isRead(r.Method):
		throttles = append(throttles, throttle("public-writes", key, WriteLimits))
	case isHeavy(r.URL.Path):
		throttles = append(throttles, throttle("public-heavy", key, HeavyLimits))
	}

	handler := next
	for i := len(throttles) - 1; i >= 0; i-- {
		t, inner := throttles[i], handler
		handler = func(r *web.Request) *web.Response { return t.Handle(r, inner) }
	}

	return handler(r)
}

func throttle(bucket, key string, limits []rate.Limit) middleware.Throttle {
	return middleware.Throttle{Limit: limits[0], And: limits[1:], Bucket: bucket, By: key}
}

func isRead(method string) bool {
	return method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions
}

func isHeavy(path string) bool {
	for _, p := range heavyPaths {
		if path == p || strings.HasPrefix(path, p+"/") {
			return true
		}
	}

	return false
}

// clientIP is the address the rate limits count by: Fly-Client-IP, which Fly's
// proxy sets to the address that connected to it, else the request's address.
// X-Forwarded-For is not used: Fly adds to the list a client sends, so its
// first entry is whatever the client claims.
func clientIP(r *web.Request) string {
	if addr, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get("Fly-Client-IP"))); err == nil {
		return "ip:" + addr.Unmap().String()
	}

	return "ip:" + r.IP()
}

// ContentSecurityPolicy fits the demo: its own scripts and styles, inline
// style attributes of the generated SVG, data: images of the captcha, and
// no eval, no plugins and no framing.
const ContentSecurityPolicy = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'self'; " +
	"form-action 'self'; frame-ancestors 'none'"

func securityHeaders(r *web.Request, res *web.Response) {
	if res == nil {
		return
	}
	h := res.Header
	if h == nil {
		h = http.Header{}
		res.Header = h
	}
	h.Set("X-Robots-Tag", "noindex, nofollow")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")
	h.Set("Content-Security-Policy", ContentSecurityPolicy)
	if r.IsSecure() {
		h.Set("Strict-Transport-Security", "max-age=31536000")
	}
}

// OnPublic applies rules only in the public demo, so the local demo keeps
// its behavior:
//
//	rule.Field(&f.Body, rule.Required, ozsuite.OnPublic(rule.Max(20000)))
func OnPublic(rules ...validation.Rule) validation.Rule { return onPublic(rules) }

type onPublic []validation.Rule

// Validate implements validation.Rule.
func (rules onPublic) Validate(ctx context.Context, field validation.Field) error {
	if !IsPublic(ctx) {
		return nil
	}
	for _, rule := range rules {
		if err := rule.Validate(ctx, field); err != nil {
			return err
		}
	}

	return nil
}

// LocalPath is a validation rule for a redirect target: a path on this site,
// so the demo cannot be used as an open redirect. It refuses a scheme, a
// protocol-relative "//", backslashes (browsers read "/\" as "//") and
// whitespace and control characters (browsers drop tabs and newlines, so
// "/\t/evil.com" would become "//evil.com").
type LocalPath struct{}

// Validate implements validation.Rule.
func (LocalPath) Validate(_ context.Context, field validation.Field) error {
	if field.Empty() {
		return nil
	}
	if err := CheckLocalPath(field.String()); err != nil {
		return field.Fail("The :attribute field must be a path on this site, such as /posts: " + err.Error())
	}

	return nil
}

// CheckLocalPath returns why target is not a relative path on this site, or
// nil.
func CheckLocalPath(target string) error {
	switch {
	case !strings.HasPrefix(target, "/"):
		return errors.New("it must start with /")
	case strings.HasPrefix(target, "//"):
		return errors.New("it must not start with //")
	case strings.Contains(target, `\`):
		return errors.New("it must not contain a backslash")
	}
	for _, c := range target {
		if c <= ' ' || c == 0x7f {
			return fmt.Errorf("it must not contain spaces or control characters")
		}
	}

	return nil
}

// The configure functions below run in the public demo only.

// publicGeoIP keeps every lookup on the embedded test database: no web
// service, no fallback, no database download.
func (d *Demo) publicGeoIP(c *geoip.Config) {
	if !d.public {
		return
	}
	c.Driver = geoip.DriverMaxMindDatabase
	c.Fallback = nil
	c.Drivers = nil
	c.DatabasePath = defaultGeoIPDatabase
}

// publicCloudflare does not schedule the download of the Cloudflare ranges.
func (d *Demo) publicCloudflare(c *cloudflare.Config) {
	if d.public {
		c.Schedule = false
	}
}

// publicDisposableEmail does not schedule the download of the domain list.
func (d *Demo) publicDisposableEmail(c *disposableemail.Config) {
	if d.public {
		c.UpdateSchedule = ""
	}
}

// publicGraphQL bounds the queries of the GraphQL endpoint.
func (d *Demo) publicGraphQL(c *lighthouse.Config) {
	if !d.public {
		return
	}
	c.MaxQueryDepth = MaxGraphQLDepth
	c.MaxQueryComplexity = MaxGraphQLComplexity
	c.PaginationMaxCount = MaxGraphQLPage
	c.Debug = false
}

// TooLong is for the forms that bind their input without validation rules: in
// the public demo it answers with a validation error for the first value
// longer than max characters, and with nil otherwise or in the local demo.
func TooLong(ctx context.Context, max int, values map[string]string) *web.Response {
	if !IsPublic(ctx) {
		return nil
	}
	for _, field := range slices.Sorted(maps.Keys(values)) {
		if utf8.RuneCountInString(values[field]) > max {
			return web.Invalid(field, fmt.Sprintf("The %s field must not be longer than %d characters on the public demo.", field, max))
		}
	}

	return nil
}
