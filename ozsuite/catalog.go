package ozsuite

// Package is one OzSuite package as listed on the home page.
type Package struct {
	// Name is the directory of the package in the ozsuite-go repository.
	Name    string
	Summary string
	Group   string
	// Page is the path of the demo page that shows the package.
	Page string
}

// Module returns the import path of the package's Laravel Go adapter.
func (p Package) Module() string { return "github.com/ozkanozcan/ozsuite-go/laravelgo/" + p.Name }

// DocsURL returns the package's page on pkg.go.dev.
func (p Package) DocsURL() string { return "https://pkg.go.dev/" + p.Module() }

// Page is one demo page of the navigation.
type Page struct {
	Title string
	Path  string
}

// PageGroup is one menu of the navigation.
type PageGroup struct {
	Title string
	Pages []Page
}

// PageGroups is the navigation, in menu order.
var PageGroups = []PageGroup{
	{Title: "Forms", Pages: []Page{
		{"Address", "/address"},
		{"Validation", "/validation"},
		{"Codes", "/codes"},
		{"Calendar", "/calendar"},
	}},
	{Title: "Content", Pages: []Page{
		{"Blog", "/posts"},
		{"Insights", "/insights"},
		{"Excel", "/excel"},
		{"Redirects", "/admin/redirects"},
	}},
	{Title: "People", Pages: []Page{
		{"Visitor", "/visitor"},
		{"Access", "/access"},
	}},
	{Title: "Integrations", Pages: []Page{
		{"GraphQL", "/graphql-examples"},
		{"Payments and APIs", "/payments"},
		{"Notifications", "/notifications"},
	}},
	{Title: "Tools", Pages: []Page{
		{"Developer", "/developer"},
	}},
}

// Pages returns every demo page in menu order.
func Pages() []Page {
	var all []Page
	for _, group := range PageGroups {
		all = append(all, group.Pages...)
	}

	return all
}

// Catalog is the catalog of the home page: all 44 OzSuite packages for
// Laravel Go, grouped.
var Catalog = []Package{
	{"turkiye", "Turkish provinces, districts, regions and postal codes, with validation rules.", "Türkiye and locale", "/address"},
	{"holidays", "Public holidays per country and year, business days, view functions.", "Türkiye and locale", "/calendar"},
	{"localization", "Locale URL prefixes (/en, /tr) and localized routes.", "Türkiye and locale", "/posts"},

	{"captcha", "Image captcha, reCAPTCHA, hCaptcha and Turnstile rules.", "Forms and security", "/validation"},
	{"disposableemail", "Rejects addresses of disposable email providers.", "Forms and security", "/validation"},
	{"purifier", "HTML sanitizer with profiles, a rule and a view function.", "Forms and security", "/validation"},
	{"xssprotection", "Middleware that cleans or blocks XSS in request input.", "Forms and security", "/validation"},
	{"cloudflare", "Cloudflare IP ranges, trusted proxies and the real client IP.", "Forms and security", "/visitor"},

	{"qrcode", "QR codes as SVG or PNG, with view functions.", "Codes and media", "/codes"},
	{"barcode", "1D and 2D barcodes in SVG, PNG and HTML.", "Codes and media", "/codes"},
	{"avatar", "Initials avatars as SVG or PNG, and Gravatar URLs.", "Codes and media", "/visitor"},
	{"hashids", "Hashids in URLs, compatible with PHP vinkla/hashids.", "Codes and media", "/posts"},

	{"slug", "URL slugs for models, correct for Turkish text.", "Content", "/posts"},
	{"breadcrumbs", "Breadcrumbs with HTML and JSON-LD output.", "Content", "/posts"},
	{"columnsortable", "Sortable table columns from the query string.", "Content", "/posts"},
	{"modelfilter", "Model filters built from request input.", "Content", "/posts"},
	{"querycache", "Caches query results, flushes them on writes.", "Content", "/posts"},
	{"revisionable", "Revision history of model changes.", "Content", "/posts"},
	{"crosssearch", "One search over several models.", "Content", "/posts"},
	{"nestedset", "Nested set trees for categories and menus.", "Content", "/posts"},
	{"redirects", "Redirect rules for missing URLs and a log of 404s.", "Content", "/admin/redirects"},

	{"trend", "Aggregates per day, week, month or year for charts.", "Data", "/insights"},
	{"fastexcel", "Excel and CSV export and import.", "Data", "/excel"},
	{"lighthouse", "SDL-first GraphQL server.", "Data", "/graphql-examples"},

	{"agent", "User agent parsing: browser, platform, device, robots.", "Visitors and access", "/visitor"},
	{"browserdetect", "Browser, platform and device detection.", "Visitors and access", "/visitor"},
	{"geoip", "GeoIP lookups with MaxMind databases and web services.", "Visitors and access", "/visitor"},
	{"bouncer", "Abilities and roles, checked per model.", "Visitors and access", "/access"},
	{"laratrust", "Roles, permissions and teams.", "Visitors and access", "/access"},

	{"mollie", "Mollie payments client.", "Payments and APIs", "/payments"},
	{"paypal", "PayPal REST API client.", "Payments and APIs", "/payments"},
	{"openai", "OpenAI API client.", "Payments and APIs", "/payments"},
	{"geocoder", "Geocoding with chained providers and a cache.", "Payments and APIs", "/payments"},

	{"telegram", "Telegram Bot API notification channel and webhooks.", "Messaging and mail", "/notifications"},
	{"whatsapp", "WhatsApp Business Cloud API notification channel.", "Messaging and mail", "/notifications"},
	{"twilio", "Twilio SMS, MMS and call notifications.", "Messaging and mail", "/notifications"},
	{"netgsm", "NetGSM SMS notifications for Turkish numbers.", "Messaging and mail", "/notifications"},
	{"iletimerkezi", "İleti Merkezi SMS notifications.", "Messaging and mail", "/notifications"},
	{"mutlucell", "Mutlucell SMS notifications.", "Messaging and mail", "/notifications"},
	{"sendgrid", "SendGrid mail transport.", "Messaging and mail", "/notifications"},

	{"seedgen", "Seeders generated from existing rows.", "Developer tools", "/developer"},
	{"migrationgen", "Migrations generated from an existing database.", "Developer tools", "/developer"},
	{"logviewer", "A log viewer page.", "Developer tools", "/developer"},
	{"logfake", "A fake logger with assertions for tests.", "Developer tools", "/developer"},
}

// Group is one heading of the home page with its packages.
type Group struct {
	Title    string
	Packages []Package
}

// Groups returns the catalog grouped, in catalog order.
func Groups() []Group {
	var groups []Group
	index := map[string]int{}
	for _, p := range Catalog {
		i, ok := index[p.Group]
		if !ok {
			i = len(groups)
			index[p.Group] = i
			groups = append(groups, Group{Title: p.Group})
		}
		groups[i].Packages = append(groups[i].Packages, p)
	}

	return groups
}
