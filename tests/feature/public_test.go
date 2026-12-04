package feature_test

import (
	"bytes"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/fastexcel"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/geoip"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/lighthouse"

	"github.com/ozkanozcan/ozsuite-go-demo/bootstrap"
	"github.com/ozkanozcan/ozsuite-go-demo/database/seeders"
	"github.com/ozkanozcan/ozsuite-go-demo/handlers/posts"
	"github.com/ozkanozcan/ozsuite-go-demo/handlers/redirects"
	"github.com/ozkanozcan/ozsuite-go-demo/ozsuite"
	"github.com/ozkanozcan/ozsuite-go-demo/tests"
)

// liveCredentials would make every provider live in the local demo.
var liveCredentials = map[string]string{
	"MOLLIE_KEY":                   "live_abcdefghijklmnopqrstuvwxyz0123",
	"PAYPAL_MODE":                  "live",
	"PAYPAL_LIVE_CLIENT_ID":        "id",
	"PAYPAL_LIVE_CLIENT_SECRET":    "secret",
	"PAYPAL_SANDBOX_CLIENT_ID":     "id",
	"PAYPAL_SANDBOX_CLIENT_SECRET": "secret",
	"OPENAI_API_KEY":               "sk-live",
	"NOMINATIM_USER_AGENT":         "Somebody/1.0",
	"GOOGLE_MAPS_API_KEY":          "key",
	"TELEGRAM_BOT_TOKEN":           "123:live",
	"TELEGRAM_CHAT_ID":             "1",
	"WHATSAPP_ACCESS_TOKEN":        "live",
	"WHATSAPP_PHONE_NUMBER_ID":     "1",
	"TWILIO_ACCOUNT_SID":           "ACLIVE",
	"TWILIO_AUTH_TOKEN":            "live",
	"TWILIO_FROM":                  "+15005550006",
	"NETGSM_USERCODE":              "live",
	"NETGSM_PASSWORD":              "live",
	"ILETIMERKEZI_KEY":             "live",
	"ILETIMERKEZI_HASH":            "live",
	"MUTLUCELL_USERNAME":           "live",
	"MUTLUCELL_PASSWORD":           "live",
	"SENDGRID_API_KEY":             "SG.live",
	"CAPTCHA_SITE_KEY":             "live",
	"CAPTCHA_SECRET":               "live",
	"GEOIP_DRIVER":                 "ipinfo",
	"GEOIP_FALLBACK":               "ip_api",
}

// publicClient builds the public demo with extra variables.
func publicClient(t *testing.T, extra map[string]string) *laraveltest.Client {
	env := map[string]string{}
	for _, name := range credentials {
		env[name] = ""
	}
	for name, value := range extra {
		env[name] = value
	}
	env["DEMO_PUBLIC"] = "true"

	return tests.New(t, laraveltest.Env(env))
}

// from returns a client whose requests come from their own address, so each
// one has rate limits of its own.
func from(c *laraveltest.Client, n int) *laraveltest.Client {
	return c.WithIP(fmt.Sprintf("203.0.113.%d", n%250+1))
}

func TestPublicDemoSendsNothingEvenWithCredentials(t *testing.T) {
	c := publicClient(t, liveCredentials)
	demo := ozsuite.DemoFrom(c.Context())
	for _, provider := range []string{"mollie", "paypal", "openai", "geocoder", "telegram", "whatsapp", "twilio", "netgsm", "iletimerkezi", "mutlucell", "sendgrid", "captcha"} {
		if demo.Live(provider) {
			t.Errorf("%s is live in the public demo", provider)
		}
	}

	c.Get("/payments").AssertOK().AssertSee("Sending is disabled on the public demo").AssertDontSee("badge live")
	c.Get("/notifications").AssertOK().AssertSee("Sending is disabled on the public demo")

	from(c, 1).Post("/payments", url.Values{"provider": {"mollie"}, "redirect_url": {"https://evil.example/"}}).
		AssertOK().AssertSee("tr_DryRun123")
	from(c, 2).Post("/payments", url.Values{"provider": {"paypal"}}).AssertOK()
	from(c, 3).Post("/payments", url.Values{"provider": {"openai"}}).AssertOK().AssertSee("resp_dryrun")
	from(c, 4).Post("/payments", url.Values{"provider": {"geocoder"}, "query": {"Ankara"}}).AssertOK()
	from(c, 5).Post("/notifications", url.Values{"channel": {"telegram"}, "recipient": {"42"}}).AssertOK()
	from(c, 6).Post("/notifications/mail", url.Values{"to": {"someone@example.com"}}).AssertOK()
	from(c, 7).Post("/validation/turnstile", url.Values{"cf-turnstile-response": {"XXXX.DUMMY.TOKEN.XXXX"}}).
		AssertOK().AssertSee("Sending is disabled on the public demo")

	for _, provider := range []string{"mollie", "paypal", "openai", "geocoder", "telegram", "sendgrid", "captcha"} {
		if len(recorderOf(c).Exchanges(provider)) == 0 {
			t.Errorf("%s did not answer from the dry-run recorder", provider)
		}
	}
}

func TestPublicDemoKeepsGeoIPOnTheEmbeddedDatabase(t *testing.T) {
	c := publicClient(t, liveCredentials)
	cfg := laravel.ServicesOf[*geoip.Package](c.Context()).Config()
	if cfg.Driver != geoip.DriverMaxMindDatabase || len(cfg.Fallback) != 0 || len(cfg.Drivers) != 0 {
		t.Errorf("geoip = %s, want the database driver only", cfg)
	}
	c.Get("/visitor?ip=81.2.69.142").AssertOK().AssertSee("81.2.69.142")
}

func TestPublicDemoTurnsTheLogViewerOff(t *testing.T) {
	c := publicClient(t, map[string]string{"LOGVIEWER_ENABLED": "true"})
	c.Get("/log-viewer").AssertNotFound()
}

func TestPublicDemoRefusesRedirectsToOtherSites(t *testing.T) {
	c := publicClient(t, nil)
	for i, target := range []string{
		"https://evil.example", "//evil.example", `/\evil.example`, "/\t/evil.example", "/\n/evil.example",
		"javascript:alert(1)", "evil.example",
	} {
		from(c, i).From("/admin/redirects").
			Post("/admin/redirects", url.Values{"from": {fmt.Sprintf("/away-%d", i)}, "to": {target}, "code": {"302"}}).
			AssertInvalid("to")
	}
	from(c, 99).Post("/admin/redirects", url.Values{"from": {"/fine"}, "to": {"/posts?from=x"}, "code": {"302"}}).
		AssertRedirect("/admin/redirects")

	if err := ozsuite.CheckLocalPath("/posts/a-b?c=d#e"); err != nil {
		t.Errorf("a local path was refused: %v", err)
	}
}

func TestPublicDemoCapsTheRulesVisitorsAdd(t *testing.T) {
	c := publicClient(t, nil)
	for i := range redirects.MaxVisitorRules {
		from(c, i).Post("/admin/redirects", url.Values{"from": {fmt.Sprintf("/r%d", i)}, "to": {"/posts"}, "code": {"302"}}).
			AssertRedirect("/admin/redirects")
	}
	from(c, 200).From("/admin/redirects").
		Post("/admin/redirects", url.Values{"from": {"/one-more"}, "to": {"/posts"}, "code": {"302"}}).
		AssertInvalid("from")
	// Replacing a rule is not one more.
	from(c, 201).Post("/admin/redirects", url.Values{"from": {"/r0"}, "to": {"/"}, "code": {"301"}}).
		AssertRedirect("/admin/redirects")
}

func postForm(title string) url.Values {
	return url.Values{"title": {title}, "body": {"<p>Body</p>"}, "status": {"published"}, "locale": {"en"}, "category_id": {"1"}}
}

func TestPublicDemoKeepsTheNewestVisitorPosts(t *testing.T) {
	c := publicClient(t, nil).Seed("blog")
	seeded := seeders.PostCount()
	for i := range posts.MaxVisitorPosts + 2 {
		from(c, i).Post("/posts", postForm(fmt.Sprintf("Visitor post %d", i))).AssertOK()
	}
	c.AssertDatabaseCount("posts", seeded+posts.MaxVisitorPosts)
	c.AssertDatabaseMissing("posts", map[string]any{"title": "Visitor post 0"})
	c.AssertDatabaseMissing("posts", map[string]any{"title": "Visitor post 1"})
	c.AssertDatabaseHas("posts", map[string]any{"title": fmt.Sprintf("Visitor post %d", posts.MaxVisitorPosts+1)})
	c.AssertDatabaseHas("posts", map[string]any{"title": "Hello from Laravel Go"})
}

func TestPublicDemoLimitsTheLengthOfInputs(t *testing.T) {
	long := strings.Repeat("a", posts.MaxPublicBody+1)
	form := postForm("Too long")
	form.Set("body", long)

	c := publicClient(t, nil).Seed("blog")
	from(c, 1).From("/posts/new").Post("/posts", form).AssertInvalid("body")
	from(c, 2).From("/payments").Post("/payments", url.Values{"provider": {"mollie"}, "description": {strings.Repeat("d", 501)}}).
		AssertInvalid("description")
	from(c, 3).From("/notifications").Post("/notifications", url.Values{"text": {strings.Repeat("t", 501)}}).
		AssertInvalid("text")
	from(c, 4).From("/validation").Post("/validation/email", url.Values{"email": {strings.Repeat("e", 250) + "@example.com"}}).
		AssertInvalid("email")

	// The local demo keeps its own limits.
	local := tests.New(t).Seed("blog")
	local.Post("/posts", form).AssertOK()
}

func TestPublicDemoRateLimitsWritesAndHeavyRoutes(t *testing.T) {
	c := publicClient(t, nil)
	client := from(c, 1)
	writes := ozsuite.WritesPerMinute
	for range writes {
		client.Post("/validation/email", url.Values{"email": {"ada@example.com"}}).AssertOK()
	}
	client.Post("/validation/email", url.Values{"email": {"ada@example.com"}}).AssertTooManyRequests().
		AssertHeaderPresent("Retry-After").AssertHeader("X-Robots-Tag", "noindex, follow")
	// Another visitor has a count of their own.
	from(c, 2).Post("/validation/email", url.Values{"email": {"ada@example.com"}}).AssertOK()

	heavy := ozsuite.HeavyPerMinute
	for range heavy {
		client.Get("/codes/qr.svg?content=hi").AssertOK()
	}
	client.Get("/codes/qr.svg?content=hi").AssertTooManyRequests()
	client.Get("/visitor/avatar.png").AssertTooManyRequests()
	// Light pages stay open.
	client.Get("/codes").AssertOK()

	c.Travel(2 * 60 * 1e9)
	client.Get("/codes/qr.svg?content=hi").AssertOK()
}

func TestPublicDemoCapsBodiesQueriesAndGraphQL(t *testing.T) {
	c := publicClient(t, nil).Seed("blog")
	client := from(c, 1)

	client.Get("/posts?title=" + strings.Repeat("a", ozsuite.MaxQuery)).AssertStatus(http.StatusRequestURITooLong)
	big := []byte(`{"query":"{ postCount }","pad":"` + strings.Repeat(" ", ozsuite.MaxGraphQLBody) + `"}`)
	client.PostBody("/graphql", "application/json", big).AssertStatus(http.StatusRequestEntityTooLarge)
	client.PostBody("/validation/email", "application/x-www-form-urlencoded", bytes.Repeat([]byte("a"), ozsuite.MaxBody+1)).
		AssertStatus(http.StatusRequestEntityTooLarge)

	nested := "id"
	for range ozsuite.MaxGraphQLDepth {
		nested = "category { posts { " + nested + " } }"
	}
	client.PostJSON("/graphql", map[string]any{"query": "{ postsPage(first: 5) { data { " + nested + " } } }"}).
		AssertOK().AssertSee("Max query depth should be 12")
	page := "postsPage(first: 20) { data { id title category { posts { id title category { name } } } } }"
	client.PostJSON("/graphql", map[string]any{"query": "{ a: " + page + " b: " + page + " c: " + page + " }"}).
		AssertOK().AssertSee("Max query complexity should be 500")
	client.PostBody("/graphql", "application/json", []byte(`{"query":"{ postCount }"}`)).AssertOK().AssertJSONPath("data.postCount", float64(24))

	cfg := lighthouse.From(c.Context()).Config()
	if cfg.MaxQueryDepth != ozsuite.MaxGraphQLDepth || cfg.MaxQueryComplexity != ozsuite.MaxGraphQLComplexity {
		t.Errorf("lighthouse limits = %d, %d", cfg.MaxQueryDepth, cfg.MaxQueryComplexity)
	}
	// The examples of the GraphQL page stay within the limits.
	from(c, 2).Get("/graphql-examples").AssertOK().AssertDontSee("Max query")
}

func TestPublicDemoCapsUploads(t *testing.T) {
	c := publicClient(t, nil)

	var book bytes.Buffer
	rows := make([]fastexcel.Row, 0, 300)
	for i := range 300 {
		rows = append(rows, fastexcel.NewRow("Name", fmt.Sprintf("Row %d", i)))
	}
	if err := newExcel(t).Export(&book, fastexcel.FormatXLSX, fastexcel.NewSheet("Rows", rows)); err != nil {
		t.Fatal(err)
	}
	from(c, 1).Upload("/excel/import", nil, webtest.File{Field: "file", Name: "rows.xlsx", Content: book.Bytes()}).
		AssertOK().AssertSee("200 data rows")

	from(c, 2).From("/excel").Upload("/excel/import", nil, webtest.File{Field: "file", Name: "rows.exe", Content: []byte("MZ\x90\x00binary")}).
		AssertInvalid("file")
	from(c, 3).From("/excel").Upload("/excel/import", nil, webtest.File{Field: "file", Name: "fake.xlsx", Content: []byte("%PDF-1.4 not a sheet")}).
		AssertInvalid("file")
	tooBig := bytes.Repeat([]byte("a,b\n"), (1<<20)/4+1024)
	from(c, 4).From("/excel").Upload("/excel/import", nil, webtest.File{Field: "file", Name: "big.csv", Content: tooBig}).
		AssertInvalid("file")
}

func TestPublicDemoHeadersBannerAndRobots(t *testing.T) {
	c := publicClient(t, nil)
	for _, path := range []string{"/", "/posts", "/no-such-page", "/css/app.css"} {
		res := c.Get(path).
			AssertHeader("X-Content-Type-Options", "nosniff").
			AssertHeader("X-Frame-Options", "DENY").
			AssertHeader("Referrer-Policy", "strict-origin-when-cross-origin").
			AssertHeaderContains("Content-Security-Policy", "frame-ancestors 'none'")
		if csp := res.Header.Get("Content-Security-Policy"); strings.Contains(csp, "unsafe-eval") {
			t.Errorf("%s: the CSP allows eval: %s", path, csp)
		}
	}
	c.Get("/").AssertSee(ozsuite.PublicBanner)
	// The test host is not the canonical host.
	c.Get("/robots.txt").AssertOK().AssertSee("Disallow: /")

	local := tests.New(t)
	local.Get("/").AssertOK().AssertDontSee(ozsuite.PublicBanner).AssertHeaderMissing("X-Robots-Tag")
	local.Get("/robots.txt").AssertNotFound()
	local.Get("/sitemap.xml").AssertNotFound()
	local.Get("/llms.txt").AssertNotFound()
}

const (
	canonicalHost = "godemo.ozkanozcan.com"
	cloudHost     = "ozsuite-go-demo.laravel.cloud"
)

// indexingClient is the public demo as it runs in production: the custom
// domain is canonical, the platform domain answers too.
func indexingClient(t *testing.T) *laraveltest.Client {
	return publicClient(t, map[string]string{
		"APP_ENV": "production", "APP_DEBUG": "false", "APP_URL": "https://" + cloudHost, "DEMO_HOSTS": canonicalHost,
	})
}

// indexable lists the home page and every page of the navigation.
func indexable() []string {
	paths := []string{"/"}
	for _, page := range ozsuite.Pages() {
		paths = append(paths, page.Path)
	}

	return paths
}

func TestPublicDemoRobotsFollowsTheHost(t *testing.T) {
	c := indexingClient(t)
	c.Get("https://" + canonicalHost + "/robots.txt").AssertOK().
		AssertSee("User-agent: *").AssertSee("Allow: /").AssertSee("Disallow: /graphql$").
		AssertSee("Sitemap: https://" + canonicalHost + "/sitemap.xml")
	other := c.Get("https://" + cloudHost + "/robots.txt").AssertOK()
	other.AssertSee("Disallow: /\n").AssertDontSee("Allow:").AssertDontSee("Sitemap:")
}

func TestPublicDemoSitemapListsTheIndexablePages(t *testing.T) {
	c := indexingClient(t)
	res := c.Get("https://"+canonicalHost+"/sitemap.xml").AssertOK().AssertHeaderContains("Content-Type", "application/xml").
		AssertSee("<?xml version=\"1.0\" encoding=\"UTF-8\"?>")
	for _, path := range indexable() {
		res.AssertSee("<loc>https://" + canonicalHost + path + "</loc>")
	}
	res.AssertDontSee(cloudHost).AssertDontSee("/posts/")
}

func TestPublicDemoOnlyIndexesTheNavigationOnTheCanonicalHost(t *testing.T) {
	c := indexingClient(t)
	canonical := "https://" + canonicalHost

	for _, path := range indexable() {
		page := from(c, len(path)).Get(canonical + path).AssertOK().AssertHeaderMissing("X-Robots-Tag")
		page.AssertSee(`<link rel="canonical" href="` + canonical + path + `">`).
			AssertSee(`<meta property="og:type" content="website">`).
			AssertSee(`<meta property="og:url" content="` + canonical + path + `">`).
			AssertSee(`<meta property="og:image" content="` + canonical + `/img/og.jpg">`).
			AssertSee(`<meta property="og:image:width" content="1200">`).
			AssertSee(`<meta property="og:image:height" content="630">`).
			AssertSee(`<meta name="twitter:card" content="summary_large_image">`).
			AssertSee(`<meta name="twitter:image" content="` + canonical + `/img/og.jpg">`)
	}
	// The query string is not part of the canonical URL.
	c.Get(canonical + "/posts?page=2&sort=title").AssertOK().AssertSee(`<link rel="canonical" href="` + canonical + `/posts">`)

	// The same page on the platform host, and paths that are not pages.
	c.Get("https://"+cloudHost+"/posts").AssertOK().AssertHeader("X-Robots-Tag", "noindex, follow").
		AssertSee(`<link rel="canonical" href="` + canonical + `/posts">`)
	for _, path := range []string{"/no-such-page", "/css/app.css", "/en/posts", "/graphql", "/captcha"} {
		c.Get(canonical+path).AssertHeader("X-Robots-Tag", "noindex, follow")
	}
	from(c, 1).Post(canonical+"/payments", url.Values{"provider": {"openai"}}).AssertHeader("X-Robots-Tag", "noindex, follow")
}

func TestPublicDemoHomeHasTheStructuredDataAndTitle(t *testing.T) {
	c := indexingClient(t)
	c.Get("https://" + canonicalHost + "/").AssertOK().
		AssertSee(fmt.Sprintf("<title>OzSuite for Laravel Go: %d packages in one live demo</title>", len(ozsuite.Catalog))).
		AssertSee(`<script type="application/ld+json">`).
		AssertSee(`"@type":"WebSite"`).AssertSee(`"@type":"Person"`).AssertSee(`"@type":"SoftwareSourceCode"`).
		AssertSee(`"codeRepository":"https://github.com/ozkanozcan/ozsuite-go-demo"`).
		AssertSee(`"sameAs":["https://github.com/ozkanozcan"]`)
	// Only the home page has them.
	c.Get("https://" + canonicalHost + "/codes").AssertOK().AssertDontSee(`"@type":"WebSite"`).
		AssertSee("<title>QR codes and barcodes · OzSuite for Laravel Go</title>")
}

func TestPublicDemoLLMsTxtListsThePages(t *testing.T) {
	c := indexingClient(t)
	res := c.Get("https://"+canonicalHost+"/llms.txt").AssertOK().AssertHeaderContains("Content-Type", "text/plain; charset=utf-8").
		AssertSee("# OzSuite for Laravel Go").AssertSee("\n> ").AssertSee("## Pages").AssertSee("## Source").
		AssertSee("https://github.com/ozkanozcan/ozsuite-go-demo").AssertSee("https://ozkanozcan.com")
	for _, page := range ozsuite.Pages() {
		res.AssertSee("- [" + page.Title + "](https://" + canonicalHost + page.Path + "): " + page.Description)
	}
}

func TestPageDescriptionsAreUniqueAndSized(t *testing.T) {
	seen := map[string]string{}
	check := func(path, text string) {
		if n := utf8.RuneCountInString(text); n < 110 || n > 155 {
			t.Errorf("%s: description has %d characters, want 110 to 155", path, n)
		}
		if other, ok := seen[text]; ok {
			t.Errorf("%s repeats the description of %s", path, other)
		}
		seen[text] = path
		if strings.Contains(text, "\u2014") {
			t.Errorf("%s: description has an em dash", path)
		}
	}
	check("/", ozsuite.HomeDescription())
	for _, page := range ozsuite.Pages() {
		check(page.Path, page.Description)
	}
}

func TestPublicDemoCountsByTheClientAddressBehindTrustedProxies(t *testing.T) {
	c := publicClient(t, nil)
	// The request arrives from the platform's proxy (a private address) with
	// the chain Cloudflare's edge built: whatever the client claimed, then the
	// address that connected to the edge.
	viaProxy := func(claimed string) *laraveltest.Client {
		return c.WithIP("10.0.3.7").WithHeader("X-Forwarded-For", claimed+", 203.0.113.50, 172.70.1.1")
	}
	for i := range ozsuite.WritesPerMinute {
		viaProxy(fmt.Sprintf("198.51.100.%d", i)).
			Post("/validation/email", url.Values{"email": {"ada@example.com"}}).AssertOK()
	}
	// A new claimed address does not give the client a new count.
	viaProxy("198.51.100.200").Post("/validation/email", url.Values{"email": {"ada@example.com"}}).AssertTooManyRequests()
	// Another client behind the same proxy has a count of its own.
	c.WithIP("10.0.3.7").WithHeader("X-Forwarded-For", "203.0.113.51, 172.70.1.1").
		Post("/validation/email", url.Values{"email": {"ada@example.com"}}).AssertOK()
	// A client that connects directly cannot pick an address with the header.
	for range ozsuite.WritesPerMinute {
		c.WithIP("203.0.113.60").WithHeader("X-Forwarded-For", "198.51.100.1").
			Post("/validation/email", url.Values{"email": {"ada@example.com"}}).AssertOK()
	}
	c.WithIP("203.0.113.60").WithHeader("X-Forwarded-For", "198.51.100.2").
		Post("/validation/email", url.Values{"email": {"ada@example.com"}}).AssertTooManyRequests()
}

func TestPublicDemoAnswersOnAppURLAndDemoHosts(t *testing.T) {
	production := map[string]string{
		"APP_ENV": "production", "APP_DEBUG": "false", "APP_URL": "https://ozsuite-go-demo.laravel.cloud",
		"DEMO_HOSTS": "godemo.ozkanozcan.com",
	}
	c := publicClient(t, production)
	for _, host := range []string{"ozsuite-go-demo.laravel.cloud", "godemo.ozkanozcan.com"} {
		c.Get("https://" + host + "/").AssertOK()
	}
	c.Get("https://evil.example/").AssertBadRequest()
	// The health route answers before the host check and the rate limits.
	c.Get("https://evil.example/up").AssertOK()

	// Without DEMO_HOSTS only the host of APP_URL answers.
	delete(production, "DEMO_HOSTS")
	c = publicClient(t, production)
	c.Get("https://ozsuite-go-demo.laravel.cloud/").AssertOK()
	c.Get("https://godemo.ozkanozcan.com/").AssertBadRequest()
}

func TestPublicDemoResetsItsData(t *testing.T) {
	// The reset migrates fresh, which needs a database of its own instead of
	// the transaction of RefreshDatabase.
	env := map[string]string{
		"APP_ENV": "testing", "APP_DEBUG": "true", "BCRYPT_ROUNDS": "4", "BROADCAST_CONNECTION": "discard",
		"CACHE_STORE": "memory", "FEATURE_STORE": "memory", "MAIL_MAILER": "log", "OTEL_SDK_DISABLED": "true",
		"QUEUE_CONNECTION": "sync", "SEARCH_ENGINE": "database", "SESSION_DRIVER": "memory", "SMS_SENDER": "log",
		"WORKFLOW_STORE": "memory", "DEMO_PUBLIC": "true",
		"DATABASE_URL": "sqlite:" + filepath.Join(t.TempDir(), "reset.sqlite"),
	}
	for _, name := range credentials {
		env[name] = ""
	}
	c := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(env))
	c.Command("migrate:fresh --seed --force").AssertSuccessful()

	from(c, 1).Post("/posts", postForm("Gone after the reset")).AssertOK()
	from(c, 2).Post("/admin/redirects", url.Values{"from": {"/temp"}, "to": {"/posts"}, "code": {"302"}}).
		AssertRedirect("/admin/redirects")
	from(c, 3).Post("/payments", url.Values{"provider": {"openai"}}).AssertOK()
	c.AssertDatabaseCount("posts", seeders.PostCount()+1)

	if err := c.Tick("ozsuite-public-demo-reset"); err != nil {
		t.Fatal(err)
	}

	c.AssertDatabaseCount("posts", seeders.PostCount())
	c.AssertDatabaseCount("users", 3)
	from(c, 4).Get("/admin/redirects").AssertOK().AssertDontSee("/temp").AssertSee("/old-post")
	if got := recorderOf(c).Exchanges("openai"); len(got) != 0 {
		t.Errorf("the recorder kept %d requests", len(got))
	}
}

func TestPublicDemoAllowsTheAnalyticsBeaconOnlyWithAToken(t *testing.T) {
	with := publicClient(t, map[string]string{"DEMO_ANALYTICS_TOKEN": "abc123"}).Get("/").AssertOK().
		AssertSee("https://static.cloudflareinsights.com/beacon.min.js").
		AssertSee("abc123")
	csp := with.Header.Get("Content-Security-Policy")
	t.Log(csp)
	for _, want := range []string{
		"script-src 'self' https://static.cloudflareinsights.com;",
		"connect-src 'self' https://cloudflareinsights.com;",
	} {
		if !strings.Contains(csp, want) {
			t.Errorf("the CSP lacks %q: %s", want, csp)
		}
	}

	without := publicClient(t, nil).Get("/").AssertOK().AssertDontSee("cloudflareinsights")
	if csp := without.Header.Get("Content-Security-Policy"); csp != ozsuite.ContentSecurityPolicy || strings.Contains(csp, "cloudflareinsights") {
		t.Errorf("the CSP changed without a token: %s", csp)
	}
}
