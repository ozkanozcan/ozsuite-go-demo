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
	// Description is the meta description of the page, 110 to 155 characters.
	Description string
}

// PageGroup is one menu of the navigation.
type PageGroup struct {
	Title string
	Pages []Page
}

// PageGroups is the navigation, in menu order.
var PageGroups = []PageGroup{
	{Title: "Forms", Pages: []Page{
		{"Address", "/address", "Turkish address form with cascading province and district selects, postal codes and validation rules, built on the turkiye package."},
		{"Validation", "/validation", "Validation rules for Laravel Go: image captcha, disposable email blocking, HTML purifier and XSS protection, each with a live form."},
		{"Codes", "/codes", "Generate QR codes and barcodes as SVG or PNG with the qrcode and barcode packages, and try the view functions on a live page."},
		{"Calendar", "/calendar", "Public holidays by country and year and a business day calculator, built on the holidays package and shown on a live Laravel Go page."},
	}},
	{Title: "Content", Pages: []Page{
		{"Blog", "/posts", "A localized blog on Laravel Go with slugs, hashids, nested categories, revisions, filters, sortable columns and cross-model search."},
		{"Insights", "/insights", "Charts of posts and views per day, week, month or year built with the trend package, with the numbers and the Laravel Go code beside them."},
		{"Excel", "/excel", "Export posts to Excel or CSV and import a spreadsheet with row checks, using the fastexcel package for Laravel Go."},
		{"Redirects", "/admin/redirects", "Manage redirect rules for missing URLs and read the log of 404 requests with the redirects package for Laravel Go."},
	}},
	{Title: "People", Pages: []Page{
		{"Visitor", "/visitor", "See your user agent, Cloudflare client address and GeoIP location as Laravel Go reads them, and generate an initials avatar for any name."},
		{"Access", "/access", "Roles, abilities and permissions checked per model with the bouncer and laratrust packages, shown on a live Laravel Go page."},
	}},
	{Title: "Integrations", Pages: []Page{
		{"GraphQL", "/graphql-examples", "Run example GraphQL queries against the SDL-first lighthouse server of this Laravel Go demo and read the results in the browser."},
		{"Payments and APIs", "/payments", "Mollie, PayPal, OpenAI and geocoding clients for Laravel Go, answered from a dry-run recorder so nothing leaves the demo."},
		{"Notifications", "/notifications", "Send test notifications through Telegram, WhatsApp, Twilio, NetGSM, SendGrid and more, recorded in dry-run mode for Laravel Go."},
		{"Web Push", "/webpush", "Subscribe your browser and send it a VAPID encrypted Web Push notification through the Laravel Go notification system and the webpush package."},
	}},
	{Title: "Tools", Pages: []Page{
		{"Developer", "/developer", "Developer tools for Laravel Go: generate seeders and migrations from an existing database, browse logs and test with a fake logger."},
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

// Catalog is the catalog of the home page: all 45 OzSuite packages for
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
	{"webpush", "Web Push notifications to browsers with VAPID and encrypted payloads.", "Messaging and mail", "/webpush"},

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
