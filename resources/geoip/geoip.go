// Package geoipdata embeds MaxMind's tiny GeoIP2 City test database, so the
// Visitor page can show real lookups without downloading a database.
package geoipdata

import _ "embed"

// Database is GeoIP2-City-Test.mmdb. See README.md for its license.
//
//go:embed GeoIP2-City-Test.mmdb
var Database []byte
