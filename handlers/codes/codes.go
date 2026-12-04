// Package codes shows the qrcode and barcode packages: inline SVG through the
// view functions, and SVG and PNG responses from handlers.
package codes

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"

	"go.laravel.com/web"

	core "github.com/ozkanozcan/ozsuite-go/qrcode"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/barcode"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/qrcode"
)

// maxContent keeps the demo codes small and the URLs short.
const maxContent = 300

// settings are the values of the QR form, with a default for each.
type settings struct {
	Content string
	// EC is the error correction level: L, M, Q or H.
	EC string
	// Style is "square" or "dot".
	Style string
	// Color is the module color as #rrggbb.
	Color string
	// Error says why the code cannot be drawn.
	Error string
}

// Query returns the settings as the query string of the download routes.
func (s settings) Query() string {
	return url.Values{"content": {s.Content}, "ec": {s.EC}, "style": {s.Style}, "color": {s.Color}}.Encode()
}

var (
	levels = []string{"L", "M", "Q", "H"}
	styles = []string{"square", "dot"}
)

// spec is one barcode of the table.
type spec struct {
	Type  barcode.Type
	Label string
	// Digits says the code takes the digits field, otherwise the text field.
	Digits bool
}

var specs = []spec{
	{barcode.Code128, "Code 128", false},
	{barcode.Code39, "Code 39", false},
	{barcode.EAN13, "EAN-13", true},
	{barcode.ITF, "Interleaved 2 of 5", true},
	{barcode.QR, "QR code", false},
	{barcode.DataMatrix, "Data Matrix", false},
	{barcode.PDF417, "PDF417", false},
	{barcode.Aztec, "Aztec", false},
}

// item is a barcode ready to draw, or the reason it cannot be.
type item struct {
	Type  barcode.Type
	Label string
	Data  string
	Is2D  bool
	Error string
}

// page is the data of the codes view.
type page struct {
	QR      settings
	Levels  []string
	Styles  []string
	Text    string
	Digits  string
	Barcode []item
}

// Show renders the QR code and the barcodes of the form's values.
func Show(r *web.Request) *web.Response {
	qr := qrSettings(r)
	qr.Error = validateQR(r, qr)

	text := value(r, "text", "OZSUITE-GO 2026")
	digits := value(r, "digits", "5901234123457")

	view := page{QR: qr, Levels: levels, Styles: styles, Text: text, Digits: digits}
	for _, s := range specs {
		data := text
		if s.Digits {
			data = digits
		}
		it := item{Type: s.Type, Label: s.Label, Data: data, Is2D: s.Type.Is2D()}
		if err := barcode.Validate(s.Type, data); err != nil {
			it.Error = err.Error()
		}
		view.Barcode = append(view.Barcode, it)
	}

	return web.View("codes", view)
}

// QRSVG answers with the QR code as an SVG image.
func QRSVG(r *web.Request) *web.Response {
	s := qrSettings(r)
	if msg := validateQR(r, s); msg != "" {
		return web.Abortf(http.StatusUnprocessableEntity, "%s", msg)
	}

	return qrcode.SVGResponse(builder(r, s), s.Content)
}

// QRPNG answers with the QR code as a PNG download.
func QRPNG(r *web.Request) *web.Response {
	s := qrSettings(r)
	if msg := validateQR(r, s); msg != "" {
		return web.Abortf(http.StatusUnprocessableEntity, "%s", msg)
	}

	return qrcode.PNGResponse(builder(r, s), s.Content).
		WithHeader("Content-Disposition", `attachment; filename="qrcode.png"`)
}

// BarcodeSVG answers with ?data= as a barcode of ?type=, an SVG image.
func BarcodeSVG(r *web.Request) *web.Response {
	g, data, bad := barcodeOf(r)
	if bad != nil {
		return bad
	}

	return barcode.SVGResponse(g, data)
}

// BarcodePNG is BarcodeSVG as a PNG image.
func BarcodePNG(r *web.Request) *web.Response {
	g, data, bad := barcodeOf(r)
	if bad != nil {
		return bad
	}

	return barcode.PNGResponse(g, data)
}

func barcodeOf(r *web.Request) (barcode.Generator, string, *web.Response) {
	t, err := barcode.ParseType(r.URL.Query().Get("type"))
	if err != nil {
		return barcode.Generator{}, "", web.Abortf(http.StatusUnprocessableEntity, "%w", err)
	}
	data := r.URL.Query().Get("data")
	if utf8.RuneCountInString(data) > maxContent {
		return barcode.Generator{}, "", web.Abortf(http.StatusUnprocessableEntity, "The data is too long.")
	}

	return barcode.From(r).For(t), data, nil
}

func qrSettings(r *web.Request) settings {
	return settings{
		Content: value(r, "content", "https://laravel.com/go"),
		EC:      value(r, "ec", "M"),
		Style:   value(r, "style", "square"),
		Color:   value(r, "color", "#1d1d1f"),
	}
}

// builder starts from the configured defaults and applies the form's values.
func builder(r *web.Request, s settings) qrcode.Builder {
	b := qrcode.From(r).Size(240).ForegroundHex(s.Color)
	if level, err := core.ParseErrorCorrection(s.EC); err == nil {
		b = b.ErrorCorrection(level)
	}
	if style, err := core.ParseStyle(s.Style); err == nil {
		b = b.Style(style)
	}

	return b
}

// validateQR returns why s cannot be drawn, or "". The view functions fail the
// whole page on a bad option, so the form's values are checked first.
func validateQR(r *web.Request, s settings) string {
	if !slices.Contains(levels, s.EC) {
		return "The error correction level must be L, M, Q or H."
	}
	if !slices.Contains(styles, s.Style) {
		return "The style must be square or dot."
	}
	if utf8.RuneCountInString(s.Content) > maxContent {
		return "The content is too long for this demo."
	}
	if _, err := qrcode.ParseColor(s.Color); err != nil {
		return "The color must be a hex color such as #1d1d1f."
	}
	if _, err := builder(r, s).SVG(s.Content); err != nil {
		return err.Error()
	}

	return ""
}

// value reads a query parameter, or def when it is missing or blank.
func value(r *web.Request, name, def string) string {
	if v := strings.TrimSpace(r.URL.Query().Get(name)); v != "" {
		return v
	}

	return def
}
