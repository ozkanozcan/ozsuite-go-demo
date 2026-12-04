// Package address shows the turkiye package: provinces, districts and postal
// codes in a form that its rules validate.
package address

import (
	"fmt"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	core "github.com/ozkanozcan/ozsuite-go/turkiye"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/turkiye"

	"github.com/ozkanozcan/ozsuite-go-demo/ozsuite"
)

// page is the data of the address view.
type page struct {
	Provinces []core.Province
	// Selected is the province whose districts the form lists.
	Selected  *core.Province
	Districts []core.District
	// Accepted is the address that passed validation.
	Accepted *accepted
}

// accepted is a validated address with what the dataset knows about it.
type accepted struct {
	Street     string
	District   string
	Province   core.Province
	PostalCode string
	// Plate is the optional plate prefix the visitor typed, with its province.
	Plate         string
	PlateProvince string
}

// storeAddress is the address form. Province is the plate code or the name of
// a province, so DistrictOf and PostalCode can read it as a sibling field.
type storeAddress struct {
	Street     string `json:"street"`
	Province   string `json:"province"`
	District   string `json:"district"`
	PostalCode string `json:"postal_code"`
	Plate      string `json:"plate"`
}

// Rules implements validation.Validatable.
func (f *storeAddress) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Street, rule.Required, rule.Max(200)),
		rule.Field(&f.Province, rule.Required, ozsuite.OnPublic(rule.Max(100)), turkiye.Province{}),
		rule.Field(&f.District, rule.Required, ozsuite.OnPublic(rule.Max(100)), turkiye.DistrictOf{ProvinceField: "province"}),
		rule.Field(&f.PostalCode, rule.Required, ozsuite.OnPublic(rule.Max(10)), turkiye.PostalCode{ProvinceField: "province"}),
		rule.Field(&f.Plate, ozsuite.OnPublic(rule.Max(10)), turkiye.PlateCode{}),
	)
}

// Show renders the form. The province comes from ?province= (the form without
// JavaScript) or from the input of a failed submission.
func Show(r *web.Request) *web.Response {
	return web.View("address", newPage(r, selectedProvince(r)))
}

// Store validates the address and shows it back with its region.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[storeAddress]()
	if err != nil {
		return web.Fail(err)
	}

	data := turkiye.From(r)
	province, err := data.FindProvince(form.Province)
	if err != nil {
		return web.Fail(err)
	}

	// The rule accepted the district in any case and accent, show it spelled right.
	district, err := data.FindDistrict(province.ID, form.District)
	if err != nil {
		return web.Fail(err)
	}

	address := &accepted{
		Street:     form.Street,
		District:   district.Name,
		Province:   province,
		PostalCode: form.PostalCode,
	}
	if form.Plate != "" {
		address.Plate = form.Plate
		if p, err := data.FindProvince(form.Plate); err == nil {
			address.PlateProvince = p.Name
		}
	}

	view := newPage(r, &province)
	view.Accepted = address

	return web.View("address", view)
}

func newPage(r *web.Request, selected *core.Province) page {
	data := turkiye.From(r)
	view := page{Provinces: data.Provinces(), Selected: selected}
	if selected != nil {
		view.Districts = data.DistrictsOf(selected.ID)
	}

	return view
}

// selectedProvince reads the province from the query, else from the old input.
func selectedProvince(r *web.Request) *core.Province {
	query := strings.TrimSpace(r.URL.Query().Get("province"))
	if query == "" {
		if old, ok := r.Session().OldInput("province"); ok {
			query = strings.TrimSpace(fmt.Sprint(old))
		}
	}
	if query == "" {
		return nil
	}

	province, err := turkiye.From(r).FindProvince(query)
	if err != nil {
		return nil
	}

	return &province
}
