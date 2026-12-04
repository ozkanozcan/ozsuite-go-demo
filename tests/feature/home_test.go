package feature_test

import (
	"strings"
	"testing"

	"github.com/ozkanozcan/ozsuite-go-demo/ozsuite"
	"github.com/ozkanozcan/ozsuite-go-demo/tests"
	"go.laravel.com/laraveltest"
)

func TestTheCatalogListsEveryPackage(t *testing.T) {
	if got := len(ozsuite.Catalog); got != 44 {
		t.Fatalf("the catalog lists %d packages, want 44", got)
	}

	res := tests.New(t).Get("/").AssertOK()
	for _, p := range ozsuite.Catalog {
		res.AssertSee(p.DocsURL())
	}
}

func TestEveryPageAnswers(t *testing.T) {
	client := tests.New(t)
	for _, page := range ozsuite.Pages() {
		client.Get(page.Path).AssertOK().AssertSee("<h1>")
	}
}

func TestTheCallToActionShowsWhenItIsSwitchedOn(t *testing.T) {
	tests.New(t, laraveltest.Env(map[string]string{"DEMO_CTA": "true"})).Get("/").AssertOK().
		AssertSee("Hire me").
		AssertSee("Hire the developer behind these packages").
		AssertSee(`utm_campaign=cta#contact" rel="noopener">Start a project</a>`)
}

func TestTheCallToActionIsHiddenByDefault(t *testing.T) {
	tests.New(t).Get("/").AssertOK().
		AssertDontSee("Hire me").
		AssertDontSee("Hire the developer behind these packages").
		AssertSee("https://ozkanozcan.com/#contact")
}

func TestAnalyticsBeaconLoadsOnlyWithAToken(t *testing.T) {
	res := tests.New(t, laraveltest.Env(map[string]string{"DEMO_ANALYTICS_TOKEN": "abc123"})).Get("/").AssertOK()
	res.AssertSee(`<script defer src="https://static.cloudflareinsights.com/beacon.min.js" data-cf-beacon='{"token": "abc123"}'></script>`)

	// A hostile token cannot leave the attribute.
	evil := tests.New(t, laraveltest.Env(map[string]string{"DEMO_ANALYTICS_TOKEN": `x"'></script><b>`})).Get("/").AssertOK()
	evil.AssertSee(`{"token": "x&#34;&#39;&gt;&lt;/script&gt;&lt;b&gt;"}`)
	if strings.Contains(evil.Body, "</script><b>") {
		t.Error("the token left the attribute")
	}

	tests.New(t).Get("/").AssertOK().AssertDontSee("cloudflareinsights")
}
