package feature_test

import (
	"bytes"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/fastexcel"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/logfake"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/redirects"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/insights"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/ozsuite"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/tests"
)

// The seeded posts are two per month of 2026. The views of post i are
// 37*(i+3)%500, so January (posts 0 and 1) has 111+148 views.
func TestInsightsCountsPostsAndViewsPerMonth(t *testing.T) {
	client := tests.New(t).Seed("blog")

	trends, err := insights.Monthly(client.Context(), 2026)
	if err != nil {
		t.Fatal(err)
	}
	if len(trends.Posts) != 12 {
		t.Fatalf("got %d months, want 12", len(trends.Posts))
	}
	if got := trends.Posts[0]; got.Date != "2026-01" || got.Aggregate != 2 {
		t.Errorf("january posts = %+v, want 2 in 2026-01", got)
	}
	if got := trends.Views[0].Aggregate; got != 259 {
		t.Errorf("january views = %v, want 259", got)
	}
	if got := trends.AverageViews[0].Aggregate; got != 129.5 {
		t.Errorf("january average views = %v, want 129.5", got)
	}

	client.Get("/insights").AssertOK().
		AssertSee(`<svg viewBox`).AssertSee(`class="bar"`).AssertSee("<td>2026-01</td><td>2</td><td>259</td>")
	client.Get("/insights?year=2030").AssertOK().AssertSee("<td>2030-12</td><td>0</td><td>0</td>")
}

func TestExcelExportsPostsAndImportsThemBack(t *testing.T) {
	client := tests.New(t).Seed("blog")

	csv := client.Get("/excel/export/csv").AssertOK().AssertDownload("posts.csv").AssertHeaderContains("Content-Type", "text/csv")
	if !strings.Contains(csv.Body, "Title,Slug") || !strings.Contains(csv.Body, "calisma-sekli") {
		t.Errorf("the csv misses the header or the transliterated slug:\n%.300s", csv.Body)
	}

	xlsx := client.Get("/excel/export/xlsx").AssertOK().AssertDownload("posts.xlsx").
		AssertHeaderContains("Content-Type", "spreadsheetml")
	rows, err := newExcel(t).Import(strings.NewReader(xlsx.Body), fastexcel.FormatXLSX)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 24 || rows[0].String("Title") != "Hello from Laravel Go" || rows[1].String("Title") != "Çalışma Şekli" {
		t.Fatalf("the xlsx holds %d rows, the first is %v", len(rows), rows[0].Map())
	}

	client.Get("/excel/export/pdf").AssertNotFound()

	// Post the exported file and the csv back.
	for name, content := range map[string][]byte{"posts.xlsx": []byte(xlsx.Body), "posts.csv": []byte(csv.Body)} {
		client.Upload("/excel/import", nil, webtest.File{Field: "file", Name: name, Content: content}).
			AssertOK().AssertSee("24 data rows").AssertSee("Güzel Bir Sabah")
	}
}

func TestExcelImportReadsAWorkbookBuiltWithThePackageAndLogsIt(t *testing.T) {
	fake := logfake.New(t)
	t.Cleanup(logfake.SetDefault(fake))
	client := tests.New(t, logfake.Use(fake))

	var book bytes.Buffer
	sheet := fastexcel.NewSheet("People", []fastexcel.Row{
		fastexcel.NewRow("Name", "Ada", "Age", 36),
		fastexcel.NewRow("Name", "Grace", "Age", 45),
	})
	if err := newExcel(t).Export(&book, fastexcel.FormatXLSX, sheet); err != nil {
		t.Fatal(err)
	}

	client.Upload("/excel/import", nil, webtest.File{Field: "file", Name: "people.xlsx", Content: book.Bytes()}).
		AssertOK().AssertSee("<td>Grace</td>").AssertSee("2 data rows")

	fake.AssertLogged(func(e logfake.Entry) bool {
		return e.Level == "info" && e.Message == "Spreadsheet imported" && e.Context["file"] == "people.xlsx"
	})

	client.Post("/excel/import", url.Values{}).AssertInvalid("file")
}

func TestDeveloperShowsTheGeneratedSeederAndMigration(t *testing.T) {
	client := tests.New(t).Seed("blog")

	client.Get("/developer").AssertOK().
		AssertSee("posts_table_seeder").AssertSee("Hello from Laravel Go").
		AssertSee("schema.Create(ctx, &#34;posts&#34;").AssertSee("table.String(&#34;slug&#34;)")
}

func TestLogViewerShowsTheLogFilesOfTheApplication(t *testing.T) {
	dir := t.TempDir()
	line := "[2026-12-04 10:00:00] testing.ERROR: Payment provider unreachable\n"
	if err := os.WriteFile(filepath.Join(dir, "laravel-2026-12-04.log"), []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}
	client := tests.New(t, laraveltest.Env(map[string]string{"LOGVIEWER_STORAGE_PATH": dir}))

	client.Get("/log-viewer").AssertOK().AssertSee("Payment provider unreachable")
	client.Get("/developer").AssertOK().AssertSee("Payment provider unreachable").AssertSee(`href="/log-viewer"`)
}

func TestLogViewerIsOffOrGuardedOutsideDevelopment(t *testing.T) {
	production := map[string]string{"APP_ENV": "production", "APP_DEBUG": "false", "APP_URL": "http://example.com"}

	// Off by default: the app starts and the page says so.
	client := tests.New(t, laraveltest.Env(production))
	client.Get("/log-viewer").AssertNotFound()
	client.Get("/developer").AssertOK().AssertSee("The viewer is off in this environment")

	// Switched on: the package would refuse to start unguarded, so only the admin gets in.
	production["LOGVIEWER_ENABLED"] = "true"
	client = tests.New(t, laraveltest.Env(production))
	client.Get("/log-viewer").AssertForbidden()
}

func TestRedirectsAnswerTheRulesAndRecordTheMissingUrls(t *testing.T) {
	fake := logfake.New(t)
	t.Cleanup(logfake.SetDefault(fake))
	client := tests.New(t, logfake.Use(fake)).WithoutRedirects()

	client.Get("/old-post").AssertMovedPermanently().AssertRedirect("/posts")
	client.Get("/old-blog/hello").AssertFound().AssertRedirect("/posts?from=hello")

	// The fallback route still answers 404 for a URL without a rule.
	client.Get("/no-such-page").AssertNotFound()
	client.Get("/no-such-page").AssertNotFound()

	client.Get("/admin/redirects").AssertOK().AssertSee("/no-such-page").AssertSee("/old-post")
	missing := ozsuite.RedirectsFrom(client.Context()).Missing.List()
	if len(missing) != 1 || missing[0].Path != "/no-such-page" || missing[0].HitCount != 2 {
		t.Errorf("missing = %+v, want /no-such-page twice", missing)
	}

	fake.AssertLogged(func(e logfake.Entry) bool {
		return e.Level == "warning" && e.Message == "404 not found" && e.Context["url"] == "/no-such-page"
	})
}

func TestRedirectsAddARuleAtRuntime(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	client.Get("/summer").AssertNotFound()

	client.Post("/admin/redirects", url.Values{"from": {"/summer"}, "to": {"/posts"}, "code": {"308"}}).
		AssertRedirect("/admin/redirects")
	client.Get("/summer").AssertPermanentRedirect().AssertRedirect("/posts")

	// A target that is another site, and a loop, are refused.
	form := client.From("/admin/redirects")
	form.Post("/admin/redirects", url.Values{"from": {"/away"}, "to": {"https://evil.example"}, "code": {"301"}}).
		AssertRedirectBackWithErrors("to")
	form.Post("/admin/redirects", url.Values{"from": {"/posts"}, "to": {"/summer"}, "code": {"301"}}).
		AssertRedirectBackWithErrors("to")

	if err := redirects.ValidateRule("/x", "/y", 301); err != nil {
		t.Error(err)
	}
}

func newExcel(t *testing.T) *fastexcel.FastExcel {
	t.Helper()
	x, err := fastexcel.DefaultConfig().New()
	if err != nil {
		t.Fatal(err)
	}

	return x
}
