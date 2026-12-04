// Package visitor shows what the user agent, browser detection, Cloudflare,
// GeoIP and avatar packages make of the visitor.
package visitor

import (
	"html/template"
	"net/url"
	"strings"

	cfcore "github.com/ozkanozcan/ozsuite-go/cloudflare"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/agent"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/avatar"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/browserdetect"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/cloudflare"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/models"
)

// Page is the data of the visitor view.
type Page struct {
	UA         UAReport
	Samples    []Sample
	Cloudflare CloudflareReport
	Locations  []LocationReport
	IPInput    string
	Avatars    AvatarReport
}

// Show renders the page. The form fields are query parameters (ua, peer,
// cf_ip, ip and name), so every result is a link.
func Show(r *web.Request) *web.Response {
	q := r.URL.Query()
	page := Page{
		UA:         ReportUA(r, q.Get("ua")),
		Samples:    Samples(),
		Cloudflare: ReportCloudflare(r, q.Get("peer"), q.Get("cf_ip")),
		Locations:  ReportLocations(r, q.Get("ip")),
		IPInput:    q.Get("ip"),
	}

	avatars, err := ReportAvatars(r, q.Get("name"))
	if err != nil {
		return web.Fail(err)
	}
	page.Avatars = avatars

	return web.View("visitor", page)
}

// AvatarSVG serves the initials avatar of the name query parameter as SVG.
func AvatarSVG(r *web.Request) *web.Response {
	return avatar.SVGResponse(avatar.Make(r, nameOf(r)).WithSize(size(r)))
}

// AvatarPNG serves the initials avatar of the name query parameter as PNG.
func AvatarPNG(r *web.Request) *web.Response {
	return avatar.PNGResponse(avatar.Make(r, nameOf(r)).WithSize(size(r)))
}

func nameOf(r *web.Request) string {
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	if name == "" {
		return "Laravel Go"
	}

	return name
}

func size(r *web.Request) int {
	if r.URL.Query().Get("size") == "128" {
		return 128
	}

	return 64
}

// Sample is a user agent to try, linked to the page.
type Sample struct {
	Label, UserAgent, Link string
}

// Samples returns a few well known user agents.
func Samples() []Sample {
	list := []Sample{
		{Label: "Desktop Chrome", UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"},
		{Label: "iPhone Safari", UserAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 17_4 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.4 Mobile/15E148 Safari/604.1"},
		{Label: "Googlebot", UserAgent: "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"},
	}
	for i := range list {
		list[i].Link = "/visitor?" + url.Values{"ua": {list[i].UserAgent}}.Encode() + "#user-agent"
	}

	return list
}

// UAReport is what agent and browserdetect find in one user agent.
type UAReport struct {
	// Source says whose user agent it is: the visitor's or the typed one.
	Source    string
	UserAgent string
	Agent     agent.Info
	Detection *browserdetect.Detection
}

// ReportUA parses typed, or the request's own user agent when typed is empty.
func ReportUA(r *web.Request, typed string) UAReport {
	if strings.TrimSpace(typed) == "" {
		return UAReport{
			Source:    "your browser",
			UserAgent: r.UserAgent(),
			Agent:     agent.Request(r).Parse(),
			Detection: browserdetect.Detect(r),
		}
	}

	return UAReport{
		Source:    "the form",
		UserAgent: typed,
		Agent:     agent.From(r).Parse(typed).Parse(),
		Detection: browserdetect.From(r).Parse(typed),
	}
}

// CloudflareReport shows the real client IP logic.
type CloudflareReport struct {
	RangeCount   int
	IPv4, IPv6   []string
	Enabled      bool
	Behind       bool
	RealIP       string
	KernelIP     string
	Peer         string
	HeaderSent   string
	SimPeer      string
	SimHeader    string
	SimResult    string
	SimTrusted   bool
	SimSubmitted bool
}

// ReportCloudflare reads what the middleware made of this request and runs the
// same rule on a peer and a CF-Connecting-IP value typed in the form.
func ReportCloudflare(r *web.Request, simPeer, simHeader string) CloudflareReport {
	service := cloudflare.From(r)
	ranges := service.Ranges(r)
	report := CloudflareReport{
		RangeCount: ranges.Len(),
		IPv4:       cfcore.BundledIPv4,
		IPv6:       cfcore.BundledIPv6,
		Enabled:    service.Enabled(),
		Behind:     cloudflare.BehindCloudflare(r),
		RealIP:     cloudflare.IP(r),
		KernelIP:   r.IP(),
		Peer:       r.RemoteAddr,
		HeaderSent: r.Header.Get(cfcore.ConnectingIPHeader),
		SimPeer:    strings.TrimSpace(simPeer),
		SimHeader:  strings.TrimSpace(simHeader),
	}
	if report.SimPeer != "" {
		report.SimSubmitted = true
		report.SimResult, report.SimTrusted = SimulateRealIP(ranges, report.SimPeer, report.SimHeader)
	}

	return report
}

// SimulateRealIP applies the rule of the Cloudflare middleware: the
// CF-Connecting-IP header counts only when the connection comes from a
// Cloudflare range. It returns the client address and whether the header was
// believed.
func SimulateRealIP(ranges cloudflare.Ranges, peer, header string) (string, bool) {
	addr, ok := cfcore.PeerAddr(peer)
	if !ok {
		return "not an IP address: " + peer, false
	}
	if ip, believed := cfcore.ClientIP(addr, header, ranges); believed {
		return ip.String(), true
	}

	return addr.String(), false
}

// AvatarReport holds the avatars of the seeded users and of a typed name.
type AvatarReport struct {
	Users []UserAvatar
	Typed TypedAvatar
}

// UserAvatar is the avatar of one seeded user.
type UserAvatar struct {
	Name, Email, Initials, Gravatar string
	SVG                             template.HTML
}

// TypedAvatar is the avatar of a name typed in the form.
type TypedAvatar struct {
	Name, Initials, SVGLink, PNGLink, Gravatar string
	SVG                                        template.HTML
	Submitted                                  bool
}

// ReportAvatars makes the initials avatars. Gravatar URLs are only built, never fetched.
func ReportAvatars(r *web.Request, typed string) (AvatarReport, error) {
	users, err := model.Query[models.User]().OrderBy("id").Get(r)
	if err != nil {
		return AvatarReport{}, err
	}
	var report AvatarReport
	for _, u := range users {
		a := avatar.Make(r, u.Name)
		report.Users = append(report.Users, UserAvatar{
			Name: u.Name, Email: u.Email, Initials: a.Initials(),
			SVG: template.HTML(a.WithSize(64).SVG()), Gravatar: avatar.Make(r, u.Email).Gravatar(),
		})
	}

	name := strings.TrimSpace(typed)
	if name == "" {
		name = "Laravel Go"
	}
	a := avatar.Make(r, name)
	query := url.Values{"name": {name}}.Encode()
	report.Typed = TypedAvatar{
		Name: name, Initials: a.Initials(), SVG: template.HTML(a.WithSize(96).SVG()),
		SVGLink: "/visitor/avatar.svg?" + query, PNGLink: "/visitor/avatar.png?" + query,
		Gravatar: a.Gravatar(), Submitted: strings.TrimSpace(typed) != "",
	}

	return report, nil
}
