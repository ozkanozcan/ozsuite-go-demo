package visitor

import (
	"strings"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/geoip"
	"go.laravel.com/web"
)

// testAddresses are in MaxMind's test database.
var testAddresses = []string{"81.2.69.142", "89.160.20.112"}

// LocationReport is one lookup.
type LocationReport struct {
	Label    string
	Location geoip.Location
	Error    string
}

// ReportLocations locates the visitor, the test addresses and the typed
// address (when there is one).
func ReportLocations(r *web.Request, typed string) []LocationReport {
	reports := []LocationReport{lookupVisitor(r)}
	for _, ip := range testAddresses {
		reports = append(reports, lookup(r, "Test record", ip))
	}
	if ip := strings.TrimSpace(typed); ip != "" {
		reports = append(reports, lookup(r, "Typed address", ip))
	}

	return reports
}

// lookupVisitor never fails: a private or local visitor gets the package's
// default location.
func lookupVisitor(r *web.Request) LocationReport {
	return LocationReport{Label: "Your address (" + r.IP() + ")", Location: geoip.Locate(r)}
}

func lookup(r *web.Request, label, ip string) LocationReport {
	report := LocationReport{Label: label + " " + ip}
	loc, err := geoip.From(r).Locate(r, ip)
	if err != nil {
		report.Error = err.Error()
		loc = geoip.From(r).DefaultLocation()
	}
	report.Location = loc

	return report
}
