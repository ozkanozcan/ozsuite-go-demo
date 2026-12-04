// Package districts is the small JSON endpoint behind the address form.
package districts

import (
	"errors"
	"net/http"

	"go.laravel.com/web"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/turkiye"
)

// Index lists the districts of ?province=, a name or a plate code, in Turkish
// alphabetical order. An unknown province answers 404.
func Index(r *web.Request) *web.Response {
	data := turkiye.From(r)

	province, err := data.FindProvince(r.URL.Query().Get("province"))
	if errors.Is(err, turkiye.ErrProvinceNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"province":  province,
		"districts": data.DistrictsOf(province.ID),
	})
}
