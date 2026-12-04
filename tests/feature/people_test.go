package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/agent"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/avatar"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/bouncer"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/browserdetect"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/cloudflare"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/geoip"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/laratrust"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/lighthouse"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/access"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/access/policy"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/visitor"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/models"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/tests"
)

const (
	chromeUA    = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"
	iphoneUA    = "Mozilla/5.0 (iPhone; CPU iPhone OS 17_4 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.4 Mobile/15E148 Safari/604.1"
	googlebotUA = "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"
)

func visitorURL(key, value string) string {
	return "/visitor?" + url.Values{key: {value}}.Encode()
}

func TestAgentParsesTheUserAgentOnThePage(t *testing.T) {
	client := tests.New(t)

	client.Get(visitorURL("ua", chromeUA)).AssertOK().
		AssertSeeHTML("<dt>Browser</dt><dd>Chrome 124.0.0.0</dd>").
		AssertSeeHTML("<dt>Platform</dt><dd>Windows 10.0</dd>").
		AssertSeeHTML("<dt>Device type</dt><dd>desktop</dd>")
	client.Get(visitorURL("ua", iphoneUA)).AssertOK().
		AssertSeeHTML("<dt>Device</dt><dd>iPhone</dd>").
		AssertSeeHTML("<dt>Device type</dt><dd>phone</dd>")
	client.Get(visitorURL("ua", googlebotUA)).AssertOK().
		AssertSeeHTML("<dt>Robot</dt><dd>Googlebot</dd>").
		AssertSeeHTML("<dt>Device type</dt><dd>robot</dd>")

	// Without the form field the page parses the visitor's own header.
	client.WithHeader("User-Agent", iphoneUA).Get("/visitor").AssertOK().AssertSee("your browser")

	info := agent.From(client.Context()).Parse(chromeUA).Parse()
	if info.Browser != "Chrome" || !info.IsDesktop || info.IsRobot {
		t.Fatalf("agent parsed Chrome as %+v", info)
	}
}

func TestBrowserDetectTellsBrowserEngineAndDevice(t *testing.T) {
	client := tests.New(t)
	parser := browserdetect.From(client.Context())

	chrome := parser.Parse(chromeUA)
	if chrome.BrowserFamily != "Chrome" || chrome.BrowserEngine != "Blink" || !chrome.IsWindows || !chrome.IsDesktop {
		t.Fatalf("Chrome was detected as %+v", chrome)
	}
	if phone := parser.Parse(iphoneUA); !phone.IsMobile || phone.DeviceType() != "Mobile" {
		t.Fatalf("an iPhone was detected as %+v", phone)
	}
	if bot := parser.Parse(googlebotUA); !bot.IsBot || bot.DeviceType() != "Bot" {
		t.Fatalf("Googlebot was detected as %+v", bot)
	}

	client.Get(visitorURL("ua", googlebotUA)).AssertOK().
		AssertSeeHTML("<dt>Bot</dt><dd>true</dd>").
		AssertSeeHTML("<dt>Device type</dt><dd>Bot</dd>")
}

func TestCloudflareBelievesTheHeaderOnlyFromItsRanges(t *testing.T) {
	client := tests.New(t)

	// A connection from a Cloudflare range: the header is the client.
	client.WithIP("173.245.48.10").WithHeader("CF-Connecting-IP", "203.0.113.7").Get("/visitor").AssertOK().
		AssertSeeHTML("<dt>Came through Cloudflare</dt><dd>yes</dd>").
		AssertSeeHTML("<dt>Real client IP</dt><dd>203.0.113.7</dd>")

	// Any other connection: the header is dropped, the peer stays.
	client.WithIP("198.51.100.9").WithHeader("CF-Connecting-IP", "203.0.113.7").Get("/visitor").AssertOK().
		AssertSeeHTML("<dt>Came through Cloudflare</dt><dd>no</dd>").
		AssertSeeHTML("<dt>Real client IP</dt><dd>198.51.100.9</dd>")

	// The form runs the same rule.
	query := url.Values{"peer": {"2606:4700::1"}, "cf_ip": {"203.0.113.8"}}.Encode()
	client.Get("/visitor?" + query).AssertOK().AssertSee("Real client IP: ").AssertSee("203.0.113.8")
	query = url.Values{"peer": {"192.0.2.1"}, "cf_ip": {"203.0.113.8"}}.Encode()
	client.Get("/visitor?" + query).AssertOK().AssertSee("the header is ignored")

	ranges := cloudflare.From(client.Context()).Ranges(client.Context())
	if ranges.Len() != len(cloudflare.Bundled().Strings()) || ranges.Len() < 20 {
		t.Fatalf("the service trusts %d ranges, want the bundled ones", ranges.Len())
	}
	if ip, believed := visitor.SimulateRealIP(ranges, "104.16.0.1", "203.0.113.9"); !believed || ip != "203.0.113.9" {
		t.Fatalf("a Cloudflare peer resolved to %q (believed %t)", ip, believed)
	}
}

func TestGeoIPLocatesTheTestRecords(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	london, err := geoip.From(ctx).Locate(ctx, "81.2.69.142")
	if err != nil {
		t.Fatal(err)
	}
	if london.City != "London" || london.ISOCode != "GB" || london.Default {
		t.Fatalf("81.2.69.142 is %+v", london)
	}
	linkoping, err := geoip.From(ctx).Locate(ctx, "89.160.20.112")
	if err != nil {
		t.Fatal(err)
	}
	if linkoping.ISOCode != "SE" || !strings.HasPrefix(linkoping.City, "Link") {
		t.Fatalf("89.160.20.112 is %+v", linkoping)
	}

	client.Get("/visitor").AssertOK().
		AssertSee("London").AssertSee("United Kingdom").AssertSee("Sweden").
		AssertSee("default location")
	client.Get(visitorURL("ip", "2.125.160.216")).AssertOK().AssertSee("Boxford")
	client.Get(visitorURL("ip", "not-an-ip")).AssertOK().AssertSee("Typed address")
}

func TestAvatarMakesInitialsAsSVGAndPNG(t *testing.T) {
	client := tests.New(t).Seed("users")
	ctx := client.Context()

	a := avatar.Make(ctx, "Ada Admin")
	if a.Initials() != "AA" || !strings.HasPrefix(a.SVG(), "<svg") || !strings.Contains(a.SVG(), "AA") {
		t.Fatalf("avatar of Ada Admin: %q %q", a.Initials(), a.SVG())
	}
	if gravatar := avatar.Make(ctx, "admin@example.com").Gravatar(); !strings.HasPrefix(gravatar, "https://www.gravatar.com/avatar/") {
		t.Fatalf("gravatar URL %q", gravatar)
	}

	client.Get("/visitor").AssertOK().AssertSeeHTML("<svg").AssertSee("Rita Reader").AssertSee("gravatar.com/avatar/")
	client.Get(visitorURL("name", "Grace Hopper")).AssertOK().AssertSeeHTML("<code>https://www.gravatar.com")

	svg := client.Get("/visitor/avatar.svg?name=Grace+Hopper").AssertOK().AssertHeaderContains("Content-Type", "image/svg+xml")
	if !strings.Contains(svg.Body, "GH") {
		t.Fatalf("the SVG avatar has no initials: %s", svg.Body)
	}
	png := client.Get("/visitor/avatar.png?name=Grace+Hopper").AssertOK().AssertHeader("Content-Type", "image/png")
	if !strings.HasPrefix(png.Body, "\x89PNG") {
		t.Fatal("the PNG avatar is not a PNG")
	}
}

func seededUsers(t *testing.T, client *laraveltest.Client) map[string]models.User {
	t.Helper()
	client.Seed("users", "access")
	users, err := model.Query[models.User]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	byEmail := map[string]models.User{}
	for _, u := range users {
		byEmail[u.Email] = u
	}

	return byEmail
}

func TestBouncerAndLaratrustAnswerTheSameForSeededUsers(t *testing.T) {
	client := tests.New(t)
	users := seededUsers(t, client)
	ctx := client.Context()

	want := map[string][]bool{
		"admin@example.com":  {true, true, true, true},
		"editor@example.com": {true, true, false, false},
		"reader@example.com": {true, false, false, false},
	}
	for email, answers := range want {
		id := users[email].ID
		for i, ability := range policy.Abilities {
			got, err := bouncer.From(ctx).Can(ctx, policy.Entity(id), ability)
			if err != nil || got != answers[i] {
				t.Errorf("bouncer: %s %s = %t (%v), want %t", email, ability, got, err, answers[i])
			}
			able, err := laratrust.From(ctx).User(laratrust.User(id)).IsAbleTo(ctx, ability)
			if err != nil || able != answers[i] {
				t.Errorf("laratrust: %s %s = %t (%v), want %t", email, ability, able, err, answers[i])
			}
		}
	}

	if ok, _ := bouncer.From(ctx).Is(policy.Entity(users["editor@example.com"].ID)).A(ctx, "editor"); !ok {
		t.Error("bouncer: the editor has no editor role")
	}
	if ok, _ := laratrust.From(ctx).User(laratrust.User(users["reader@example.com"].ID)).HasRole(ctx, "reader"); !ok {
		t.Error("laratrust: the reader has no reader role")
	}

	page, err := access.BuildPage(ctx)
	if err != nil || !page.Agree || len(page.Rows) != 3 {
		t.Fatalf("the matrix: %+v (%v)", page, err)
	}
	client.Get("/access").AssertOK().AssertSee("Both packages give the same answer").AssertSee("allowed").AssertSee("denied")
}

func TestTheAccessMiddlewareLetsOnlyAllowedUsersThrough(t *testing.T) {
	client := tests.New(t)
	seededUsers(t, client)

	for _, route := range []string{"/access/demo/bouncer", "/access/demo/laratrust"} {
		client.Get(route + "?as=admin@example.com").AssertOK().AssertSee("admin@example.com")
		client.Get(route + "?as=editor@example.com").AssertOK()
		client.Get(route + "?as=reader@example.com").AssertForbidden()
	}
	client.Get("/access/demo/bouncer").AssertUnauthorized()
	client.Get("/access/demo/laratrust").AssertStatus(403)
}

func TestLighthouseAnswersGraphQLOverPOSTJSON(t *testing.T) {
	client := tests.New(t).Seed("users", "blog")

	query := map[string]any{"query": `{ postCount post(slug: "hello-from-laravel-go") { title locale excerpt } }`}
	client.PostJSON("/graphql", query).AssertOK().
		AssertJSONPath("data.post.title", "Hello from Laravel Go").
		AssertJSONPath("data.post.locale", "en").
		AssertJSONPathWhere("data.post.excerpt", func(excerpt string) bool {
			return strings.HasPrefix(excerpt, "Hello from Laravel Go.") && !strings.Contains(excerpt, "<")
		})

	client.PostJSON("/graphql", map[string]any{
		"query":     `query($locale: String) { posts(locale: $locale) { title } }`,
		"variables": map[string]any{"locale": "tr"},
	}).AssertOK().AssertJSONPathWhere("data.posts", func(posts []any) bool { return len(posts) == 12 })

	client.PostJSON("/graphql", map[string]any{
		"query": `{ postsPage(first: 2) { paginatorInfo { total } data { id } } users { email } }`,
	}).AssertOK().AssertJSONPath("data.postsPage.paginatorInfo.total", float64(24)).AssertJSONCount("data.users", 3)

	if got := lighthouse.From(client.Context()).Endpoint(); got != "/graphql" {
		t.Fatalf("the endpoint is %q", got)
	}
}

func TestTheGraphQLPageRunsItsExamples(t *testing.T) {
	client := tests.New(t).Seed("users", "blog")

	client.Get("/graphql-examples").AssertOK().
		AssertSee("Hello from Laravel Go").
		AssertSee("paginatorInfo").
		AssertSee("curl -s -X POST").
		AssertSee("reader@example.com").
		AssertDontSee("Internal server error")
}
