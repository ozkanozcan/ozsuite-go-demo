package feature_test

import (
	"testing"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/ozsuite"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/tests"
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
