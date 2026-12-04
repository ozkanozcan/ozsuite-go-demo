package routes

import (
	"go.laravel.com/routing"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/xssprotection"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/address"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/calendar"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/codes"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/districts"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/validation"
)

func formsRoutes(route *routing.Router) {
	route.Get("/address", address.Show)
	route.Post("/address", address.Store)
	route.Get("/address/districts", districts.Index)
	route.Get("/validation", validation.Show)
	route.Post("/validation/image-captcha", validation.ImageCaptcha)
	route.Post("/validation/turnstile", validation.Turnstile)
	route.Post("/validation/email", validation.Email)
	route.Post("/validation/purify", validation.Purify)
	// xssprotection goes on the routes that take free text, not on the web
	// group: a global stack would also clean the raw HTML of the purifier form
	// (which must reach the purifier untouched) and any password or token field.
	route.Post("/validation/xss", validation.XSS).Name("validation.xss").Middleware(xssprotection.CleanInput{})
	route.Post("/validation/xss-off", validation.XSS).Name("validation.xss-off")
	route.Get("/codes", codes.Show)
	route.Get("/codes/qr.svg", codes.QRSVG)
	route.Get("/codes/qr.png", codes.QRPNG)
	route.Get("/codes/barcode.svg", codes.BarcodeSVG)
	route.Get("/codes/barcode.png", codes.BarcodePNG)
	route.Get("/calendar", calendar.Show)
}
