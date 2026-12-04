package ozsuite

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	laravel "go.laravel.com"

	cfcore "github.com/ozkanozcan/ozsuite-go/cloudflare"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/agent"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/avatar"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/bouncer"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/breadcrumbs"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/browserdetect"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/cloudflare"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/geoip"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/laratrust"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/lighthouse"
	lhcore "github.com/ozkanozcan/ozsuite-go/lighthouse"

	geoipdata "github.com/ozkanozcan/ozsuite-go-demo/resources/geoip"
	graphqlschema "github.com/ozkanozcan/ozsuite-go-demo/resources/graphql"
)

// The defaults of the settings the demo replaces when the .env does not set them.
const (
	defaultGeoIPDatabase = "storage/app/geoip/GeoLite2-City.mmdb"
	defaultSchemaPath    = "graphql/schema.graphql"
)

// peoplePackages returns the packages of the Visitor, Access and GraphQL pages, configured for the demo.
func peoplePackages(d *Demo) []laravel.Package {
	return []laravel.Package{
		agent.New(),
		browserdetect.New(),
		cloudflare.New(demoCloudflare, d.publicCloudflare),
		geoip.New(d.publicGeoIP, demoGeoIP),
		avatar.New(),
		bouncer.New(func(c *bouncer.Config) { c.Tables = bouncer.PrefixedTables("bouncer_") }),
		laratrust.New(),
		lighthouse.New(
			lighthouse.WithConfig(demoSchema),
			lighthouse.WithConfig(d.publicGraphQL),
			lighthouse.Resolver("PostExcerpt", postExcerpt),
		),
	}
}

// demoCloudflare trusts the bundled Cloudflare ranges instead of fetching them,
// and turns the real IP middleware on.
func demoCloudflare(c *cloudflare.Config) {
	c.ReplaceIP = true
	c.GetProxies = func(context.Context) ([]string, error) {
		return append(append([]string{}, cfcore.BundledIPv4...), cfcore.BundledIPv6...), nil
	}
}

// demoGeoIP reads MaxMind's test database that is embedded in the binary, unless
// GEOIP_DATABASE_PATH names a database of your own.
func demoGeoIP(c *geoip.Config) {
	if c.DatabasePath == defaultGeoIPDatabase {
		c.DatabasePath = materialize("GeoIP2-City-Test.mmdb", geoipdata.Database)
	}
}

// demoSchema serves the embedded schema unless LIGHTHOUSE_SCHEMA_PATH names a file.
func demoSchema(c *lighthouse.Config) {
	if c.SchemaPath == defaultSchemaPath {
		c.SchemaPath = materialize("schema.graphql", graphqlschema.SDL)
	}
}

var htmlTag = regexp.MustCompile(`<[^>]*>`)

// postExcerpt is the @field resolver of Post.excerpt.
func postExcerpt(p lhcore.ResolveParams) (any, error) {
	row, _ := p.Root.(lhcore.Row)
	body, _ := row["body"].(string)
	body = strings.Join(strings.Fields(htmlTag.ReplaceAllString(body, " ")), " ")
	if runes := []rune(body); len(runes) > 60 {
		return string(runes[:60]) + "...", nil
	}

	return body, nil
}

// materialize writes an embedded file to the temp directory and returns its
// path, for packages that read their data from a file path. A failure returns
// the name unchanged, which the package then reports as a missing file.
func materialize(name string, data []byte) string {
	dir := filepath.Join(os.TempDir(), "ozsuite-go-demo")
	path := filepath.Join(dir, name)
	if os.MkdirAll(dir, 0o755) != nil {
		return name
	}
	tmp, err := os.CreateTemp(dir, name+".*")
	if err != nil {
		return name
	}
	_, werr := tmp.Write(data)
	if cerr := tmp.Close(); werr != nil || cerr != nil || os.Rename(tmp.Name(), path) != nil {
		os.Remove(tmp.Name())
		return name
	}

	return path
}

// peopleCrumbs defines the breadcrumbs of the Visitor, Access and GraphQL routes below the page
// trails that crumbs.go defines.
func peopleCrumbs(*breadcrumbs.Registry) error { return nil }
