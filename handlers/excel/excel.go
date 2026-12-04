// Package excel shows the fastexcel package: posts exported as XLSX or CSV
// and a file imported back.
package excel

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/fastexcel"

	"github.com/ozkanozcan/ozsuite-go-demo/models"
	"github.com/ozkanozcan/ozsuite-go-demo/ozsuite"
)

// previewRows is how many imported rows the page prints; the import itself
// stops at maxRows.
const (
	previewRows   = 25
	maxRows       = 1000
	maxPublicRows = 200
)

type page struct {
	Imported *importResult
}

type importResult struct {
	File    string
	Format  string
	Headers []string
	Rows    [][]string
	Total   int
}

// ImportForm is the upload form of the import. The size is in kilobytes.
type ImportForm struct {
	File *web.Upload `json:"file"`
}

// Rules requires a file of at most 2 MB. The public demo takes at most 1 MB
// and only a spreadsheet, by its name and by its content.
func (f *ImportForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.File, rule.Required, rule.Max(2048),
		ozsuite.OnPublic(rule.Max(1024), rule.Extensions("xlsx", "ods", "csv"), rule.Mimes("xlsx", "ods", "csv", "txt")),
	))
}

// Show renders the export links and the import form.
func Show(r *web.Request) *web.Response {
	return web.View("excel", page{})
}

// Export downloads every post as xlsx or csv, as {format} in the path says.
func Export(r *web.Request) *web.Response {
	format := r.PathValue("format")
	if format != "xlsx" && format != "csv" {
		return web.Abort(http.StatusNotFound)
	}

	posts, err := model.Query[models.Post]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	sheet := fastexcel.NewSheet("Posts", fastexcel.MapSlice(posts, postRow))
	// Titles are user text: a title that starts with "=" stays text.
	x := fastexcel.From(r).EscapeFormulas(true)

	return fastexcel.Download(x, "posts."+format, sheet)
}

// Import reads an uploaded xlsx, ods or csv file and shows the rows in it.
// It does not write them to the database.
func Import(r *web.Request) *web.Response {
	form, err := r.Validate[ImportForm]()
	if err != nil {
		return web.Fail(err)
	}

	limit := maxRows
	if ozsuite.IsPublic(r) {
		limit = maxPublicRows
	}
	rows, err := fastexcel.ImportUpload(fastexcel.From(r).LimitRows(limit), form.File)
	if err != nil {
		return web.Abortf(http.StatusUnprocessableEntity, "The file could not be read as a spreadsheet: %v", err)
	}
	slog.InfoContext(r, "Spreadsheet imported", "file", form.File.Name, "rows", len(rows))

	return web.View("excel", page{Imported: summarize(form.File, rows)})
}

func postRow(p models.Post) (fastexcel.Row, bool) {
	return fastexcel.NewRow(
		"ID", p.ID,
		"Title", p.Title,
		"Slug", p.Slug,
		"Locale", p.Locale,
		"Status", p.Status,
		"Views", p.Views,
		"Published at", formatTime(p.PublishedAt),
		"Created at", p.CreatedAt.Format(time.DateTime),
	), true
}

func formatTime(t *time.Time) string {
	if t == nil {
		return ""
	}

	return t.Format(time.DateTime)
}

func summarize(file *web.Upload, rows []fastexcel.Row) *importResult {
	result := &importResult{File: file.Name, Format: fastexcel.UploadFormat(file).String(), Total: len(rows)}
	if len(rows) > 0 {
		result.Headers = rows[0].Keys
	}
	for _, row := range rows[:min(len(rows), previewRows)] {
		cells := make([]string, row.Len())
		for i, v := range row.Values {
			cells[i] = fmt.Sprint(v)
		}
		result.Rows = append(result.Rows, cells)
	}

	return result
}
