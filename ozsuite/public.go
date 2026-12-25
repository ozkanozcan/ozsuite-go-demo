package ozsuite

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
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

	cfcore "github.com/ozkanozcan/ozsuite-go/cloudflare"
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
//   - adds security headers to every response, and noindex to everything but
//     the home page and the pages of the navigation on the canonical host
//     (see seo.go), with a robots.txt, a sitemap.xml and an llms.txt;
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

// ShowsCTA reports whether the application ctx carries shows the "Hire me"
// link and the offer box (DEMO_CTA=true). Without an application it reports
// false.
func ShowsCTA(ctx context.Context) (cta bool) {
	defer func() {
		if recover() != nil {
			cta = false
		}
	}()

	return DemoFrom(ctx).cta
}

// AnalyticsToken returns the Cloudflare Web Analytics token of the application
// ctx carries (DEMO_ANALYTICS_TOKEN), or "" when analytics are off or there is
// no application.
func AnalyticsToken(ctx context.Context) (token string) {
	defer func() {
		if recover() != nil {
			token = ""
		}
	}()

	return DemoFrom(ctx).analyticsToken
}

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
	graphQL := app.Env().String("LIGHTHOUSE_ROUTE_URI", "/graphql")
	proxies := app.Env().List("DEMO_TRUSTED_PROXIES")
	if len(proxies) == 0 {
		proxies = DefaultTrustedProxies()
	}
	app.Middleware(func(m *laravel.Middleware) {
		// On Laravel Cloud the framework trusts every proxy ("*"), and with
		// every hop trusted r.IP() is the first X-Forwarded-For entry, which
		// a client may write itself. Trusting only the proxies in front of
		// the application makes r.IP() the last address no trusted proxy
		// added: the one Cloudflare's edge appended for the connection it
		// accepted. The rate limits count by it.
		m.Proxies = proxies
		m.Global.Prepend(publicGuard{demo: d, graphQL: graphQL})
	})
	app.Web(func(route *routing.Router, _ *config.Config) {
		route.Get("/robots.txt", d.robots(graphQL))
		route.Get("/sitemap.xml", d.sitemap)
		route.Get("/llms.txt", d.llms)
	})
	app.Ticks(laravel.Tick{
		Name:  "ozsuite-public-demo-reset",
		Every: ResetEvery,
		When:  func(host laravel.Host) bool { return host.IsServer() },
		Run:   Reset,
	})
}

// publicGuard is the global middleware of the public demo. It runs first, so
// its headers reach every response, the 429 and 413 answers included.
type publicGuard struct {
	demo    *Demo
	graphQL string
}

func (g publicGuard) Handle(r *web.Request, next web.Next) *web.Response {
	res := g.guard(r, next)
	g.demo.securityHeaders(r, res)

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

	key := "ip:" + r.IPNetwork()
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

// DefaultTrustedProxies are the proxies the public demo trusts for the
// X-Forwarded-* headers when DEMO_TRUSTED_PROXIES is empty: the private and
// loopback networks of the platform's own proxies, and Cloudflare's edge,
// which Laravel Cloud puts in front of every application.
func DefaultTrustedProxies() []string {
	private := []string{
		"127.0.0.0/8", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "100.64.0.0/10", "169.254.0.0/16",
		"::1/128", "fc00::/7", "fe80::/10",
	}

	return slices.Concat(private, cfcore.BundledIPv4, cfcore.BundledIPv6)
}

// trustedHosts is the host list of DEMO_HOSTS: the host of APP_URL and its
// subdomains, plus each listed host (an exact host, "*.example.com" or "*").
// It returns nil when DEMO_HOSTS is empty, which keeps the framework's
// default of APP_URL's host and its subdomains.
func trustedHosts(appURL string, extra []string) []string {
	if len(extra) == 0 {
		return nil
	}
	var hosts []string
	if u, err := url.Parse(appURL); err == nil && u.Hostname() != "" {
		hosts = append(hosts, u.Hostname(), "*."+u.Hostname())
	}
	for _, h := range extra {
		if h = strings.ToLower(strings.TrimSpace(h)); h != "" {
			hosts = append(hosts, h)
		}
	}

	return hosts
}

// ContentSecurityPolicy fits the demo: its own scripts and styles, inline
// style attributes of the generated SVG, data: images of the captcha, and
// no eval, no plugins and no framing.
const ContentSecurityPolicy = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'self'; " +
	"form-action 'self'; frame-ancestors 'none'"

// Hosts of Cloudflare Web Analytics, allowed by the CSP only when
// DEMO_ANALYTICS_TOKEN is set.
const (
	analyticsScriptHost  = "https://static.cloudflareinsights.com"
	analyticsConnectHost = "https://cloudflareinsights.com"
)

// contentSecurityPolicy is ContentSecurityPolicy, plus the hosts of the
// Cloudflare Web Analytics beacon when DEMO_ANALYTICS_TOKEN is set.
func (d *Demo) contentSecurityPolicy() string {
	if d.analyticsToken == "" {
		return ContentSecurityPolicy
	}

	return strings.NewReplacer(
		"script-src 'self';", "script-src 'self' "+analyticsScriptHost+";",
		"connect-src 'self';", "connect-src 'self' "+analyticsConnectHost+";",
	).Replace(ContentSecurityPolicy)
}

func (d *Demo) securityHeaders(r *web.Request, res *web.Response) {
	if res == nil {
		return
	}
	h := res.Header
	if h == nil {
		h = http.Header{}
		res.Header = h
	}
	if d.noIndex(r, res) {
		h.Set("X-Robots-Tag", "noindex, follow")
	}
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")
	h.Set("Content-Security-Policy", d.contentSecurityPolicy())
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
