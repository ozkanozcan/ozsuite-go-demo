package feature_test

import (
	"testing"

	"github.com/ozkanozcan/ozsuite-go-demo/ozsuite"
	"github.com/ozkanozcan/ozsuite-go-demo/tests"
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

func TestEveryPageShowsTheContactCallToAction(t *testing.T) {
	tests.New(t).Get("/").AssertOK().
		AssertSee("Need this in your project?").
		AssertSee(`<a class="button" href="https://ozkanozcan.com/#contact" rel="noopener">Get in touch</a>`)
}
