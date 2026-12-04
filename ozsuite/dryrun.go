package ozsuite

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/middleware"
)

// Exchange is one HTTP request that a package sent to the dry-run recorder
// instead of its provider.
type Exchange struct {
	// Provider is the first path segment, such as "netgsm".
	Provider string
	Method   string
	// Path is the path the provider would have received, without the
	// provider segment.
	Path    string
	Query   string
	Headers map[string]string
	Body    string
	At      time.Time
}

// PrettyBody returns the body indented when it is JSON, as sent otherwise.
func (e Exchange) PrettyBody() string {
	var out bytes.Buffer
	if json.Indent(&out, []byte(e.Body), "", "  ") == nil {
		return out.String()
	}

	return e.Body
}

// HeaderLines returns the recorded headers as sorted "Name: value" lines.
func (e Exchange) HeaderLines() []string {
	lines := make([]string, 0, len(e.Headers))
	for name, value := range e.Headers {
		lines = append(lines, name+": "+value)
	}
	sort.Strings(lines)

	return lines
}

// Recorder is a loopback HTTP server that stands in for every provider whose
// credentials are not set. The packages are built with real clients pointed at
// it, so the demo shows the exact request a provider would receive and nothing
// leaves the machine.
type Recorder struct {
	mu        sync.Mutex
	once      sync.Once
	url       string
	err       error
	exchanges []Exchange
	responses map[string]cannedResponse
}

type cannedResponse struct {
	status int
	body   string
}

// NewRecorder returns a recorder with the canned answers of the demo's
// providers. The server starts on first use.
func NewRecorder() *Recorder {
	return &Recorder{responses: map[string]cannedResponse{
		"captcha":      {http.StatusOK, `{"success":true,"hostname":"localhost","challenge_ts":"2026-01-01T00:00:00Z"}`},
		"telegram":     {http.StatusOK, `{"ok":true,"result":{"message_id":1,"date":1767225600,"chat":{"id":1,"type":"private"}}}`},
		"whatsapp":     {http.StatusOK, `{"messaging_product":"whatsapp","contacts":[{"input":"905320000000","wa_id":"905320000000"}],"messages":[{"id":"wamid.DRYRUN"}]}`},
		"twilio":       {http.StatusCreated, `{"sid":"SMDRYRUN","status":"queued"}`},
		"sendgrid":     {http.StatusAccepted, ``},
		"netgsm":       {http.StatusOK, `{"code":"00","jobid":"DRYRUN","description":"queued"}`},
		"iletimerkezi": {http.StatusOK, `{"response":{"status":{"code":200,"message":"OK"},"order":{"id":"1"}}}`},
		"mutlucell":    {http.StatusOK, `$1#1.0`},
		"mollie": {http.StatusCreated, `{"resource":"payment","id":"tr_DryRun123","mode":"test","status":"open",` +
			`"amount":{"currency":"EUR","value":"10.00"},"description":"OzSuite demo payment",` +
			`"redirectUrl":"http://localhost/payments","createdAt":"2026-01-01T00:00:00+00:00",` +
			`"_links":{"checkout":{"href":"https://www.mollie.com/checkout/select-method/DryRun123","type":"text/html"}}}`},
		"paypal": {http.StatusCreated, `{"id":"5O190127TN364715T","status":"PAYER_ACTION_REQUIRED","intent":"CAPTURE",` +
			`"links":[{"href":"https://www.sandbox.paypal.com/checkoutnow?token=5O190127TN364715T","rel":"payer-action","method":"GET"}]}`},
		"paypal/v1/oauth2/token": {http.StatusOK, `{"access_token":"A21AAdryrun","token_type":"Bearer","expires_in":32400,"app_id":"APP-DRYRUN","scope":"https://uri.paypal.com/services/payments/payment"}`},
		"openai": {http.StatusOK, `{"id":"resp_dryrun","object":"response","created_at":1767225600,"status":"completed","model":"gpt-5",` +
			`"output":[{"id":"msg_dryrun","type":"message","status":"completed","role":"assistant","content":[` +
			`{"type":"output_text","text":"A short summary of the post, written by the dry-run recorder instead of a model.","annotations":[]}]}],` +
			`"usage":{"input_tokens":12,"output_tokens":17,"total_tokens":29}}`},
		"geocoder/search": {http.StatusOK, `[{"place_id":1,"lat":"41.0082376","lon":"28.9783589","display_name":"Istanbul, Marmara Region, Turkiye",` +
			`"boundingbox":["40.8029","41.5951","28.5951","29.4551"],"address":{"city":"Istanbul","state":"Istanbul","country":"Turkiye","country_code":"tr"}}]`},
		"geocoder/reverse": {http.StatusOK, `{"place_id":2,"lat":"41.0082","lon":"28.9784","display_name":"Sultanahmet, Fatih, Istanbul, Marmara Region, 34122, Turkiye",` +
			`"address":{"suburb":"Sultanahmet","city":"Istanbul","state":"Istanbul","postcode":"34122","country":"Turkiye","country_code":"tr"}}`},
	}}
}

// URL returns the base URL of provider on the recorder, such as
// http://127.0.0.1:53211/netgsm. It starts the server on first use.
func (r *Recorder) URL(provider string) (string, error) {
	r.once.Do(r.start)
	if r.err != nil {
		return "", r.err
	}

	return r.url + "/" + provider, nil
}

// Exchanges returns the recorded requests of provider, newest first.
func (r *Recorder) Exchanges(provider string) []Exchange {
	r.mu.Lock()
	defer r.mu.Unlock()

	var out []Exchange
	for i := len(r.exchanges) - 1; i >= 0; i-- {
		if r.exchanges[i].Provider == provider {
			out = append(out, r.exchanges[i])
		}
	}

	return out
}

// Last returns the newest recorded request of provider.
func (r *Recorder) Last(provider string) (Exchange, bool) {
	all := r.Exchanges(provider)
	if len(all) == 0 {
		return Exchange{}, false
	}

	return all[0], true
}

func (r *Recorder) start() {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		r.err = err
		return
	}
	r.url = "http://" + ln.Addr().String()
	srv := &http.Server{Handler: http.HandlerFunc(r.serve), ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = srv.Serve(ln) }()
}

func (r *Recorder) serve(w http.ResponseWriter, req *http.Request) {
	body, _ := io.ReadAll(io.LimitReader(req.Body, 1<<20))
	provider, rest, _ := strings.Cut(strings.TrimPrefix(req.URL.Path, "/"), "/")

	headers := map[string]string{}
	for name, values := range req.Header {
		value := strings.Join(values, ", ")
		switch strings.ToLower(name) {
		case "authorization", "x-api-key", "api-key":
			value = redact(value)
		}
		headers[name] = value
	}

	r.mu.Lock()
	r.exchanges = append(r.exchanges, Exchange{
		Provider: provider,
		Method:   req.Method,
		Path:     "/" + rest,
		Query:    req.URL.RawQuery,
		Headers:  headers,
		Body:     string(body),
		At:       time.Now(),
	})
	if len(r.exchanges) > 200 {
		r.exchanges = r.exchanges[len(r.exchanges)-200:]
	}
	answer := r.answerFor(provider, rest)
	r.mu.Unlock()

	if strings.HasPrefix(answer.body, "{") {
		w.Header().Set("Content-Type", "application/json")
	}
	w.WriteHeader(answer.status)
	_, _ = io.WriteString(w, answer.body)
}

// answerFor picks the canned answer of the most specific key: "provider/path",
// then each shorter path prefix, then "provider". The caller holds the lock.
func (r *Recorder) answerFor(provider, rest string) cannedResponse {
	key := provider + "/" + rest
	for {
		if answer, ok := r.responses[key]; ok {
			return answer
		}
		cut := strings.LastIndex(key, "/")
		if cut < 0 {
			break
		}
		key = key[:cut]
	}

	return cannedResponse{http.StatusOK, `{}`}
}

// Reset forgets every recorded request.
func (r *Recorder) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.exchanges = nil
}

func redact(value string) string {
	scheme, _, found := strings.Cut(value, " ")
	if found {
		return scheme + " [redacted]"
	}

	return "[redacted]"
}

// Demo is the service that tells the pages which providers have real
// credentials and gives them the dry-run recorder.
type Demo struct {
	Recorder *Recorder

	mu   sync.Mutex
	live map[string]bool
	// public is DEMO_PUBLIC: the application is open to strangers, see
	// public.go.
	public bool
	// cta is DEMO_CTA: the layout shows the "Hire me" link and the offer box.
	cta bool
	// analyticsToken is DEMO_ANALYTICS_TOKEN: the layout loads Cloudflare Web
	// Analytics (cookieless) and the CSP allows its beacon. Empty means off.
	analyticsToken string
	// base is the canonical base URL, see canonicalBase.
	base string
}

// Live reports whether provider was configured from .env, so a page may
// really send through it.
func (d *Demo) Live(provider string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()

	return d.live[provider]
}

// DemoFrom returns the Demo service of the application that ctx carries.
func DemoFrom(ctx context.Context) *Demo { return laravel.ServicesOf[*Demo](ctx) }

// Register makes the Demo a package: it registers itself as a service and,
// with DEMO_PUBLIC=true, the protections of the public demo. It is the first
// package, so the configure functions of the other packages see the mode.
func (d *Demo) Register(app *laravel.Registrar) error {
	d.public = app.Env().Bool("DEMO_PUBLIC", false)
	d.cta = app.Env().Bool("DEMO_CTA", false)
	d.analyticsToken = strings.TrimSpace(app.Env().String("DEMO_ANALYTICS_TOKEN", ""))
	d.base = canonicalBase(d.public, app.Config().App.URL, app.Env().List("DEMO_HOSTS"))
	app.Services(d)
	// The application answers on the host of APP_URL and the hosts of
	// DEMO_HOSTS, such as the platform's domain next to a custom one.
	if hosts := trustedHosts(app.Config().App.URL, app.Env().List("DEMO_HOSTS")); hosts != nil {
		app.Middleware(func(m *laravel.Middleware) { m.Replace(middleware.TrustHosts{Hosts: hosts}) })
	}
	if d.public {
		d.registerPublic(app)
	}

	return nil
}
