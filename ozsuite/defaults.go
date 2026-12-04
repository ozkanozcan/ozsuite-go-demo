package ozsuite

import (
	"slices"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/geocoder"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/iletimerkezi"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/mollie"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/mutlucell"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/netgsm"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/openai"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/paypal"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/sendgrid"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/telegram"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/twilio"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/whatsapp"
)

// The configure functions below run after each package read its .env
// settings. A provider with credentials stays as configured and is marked live.
// A provider without them gets placeholder credentials and the dry-run
// recorder as its API URL, so the application starts and no request leaves the
// machine. In the public demo every provider runs against the recorder.

const placeholder = "dry-run"

func (d *Demo) dryRun(provider string, live bool) (string, bool) {
	// The public demo never reaches a provider, whatever the environment holds.
	live = live && !d.public
	d.mu.Lock()
	d.live[provider] = live
	d.mu.Unlock()
	if live {
		return "", false
	}
	url, err := d.Recorder.URL(provider)
	if err != nil {
		return "", false
	}

	return url, true
}

func (d *Demo) iletimerkezi(c *iletimerkezi.Config) {
	if url, ok := d.dryRun("iletimerkezi", c.Key != "" && c.Hash != ""); ok {
		c.Key, c.Hash, c.Sender, c.BaseURL = placeholder, placeholder, "OZSUITE", url
	}
}

func (d *Demo) mollie(c *mollie.Config) {
	if url, ok := d.dryRun("mollie", c.Key != ""); ok {
		c.Key, c.APIURL = "test_dryrundryrundryrundryrundryrun", url
	}
}

func (d *Demo) mutlucell(c *mutlucell.Config) {
	if url, ok := d.dryRun("mutlucell", c.Username != "" && c.Password != ""); ok {
		c.Username, c.Password, c.Originator, c.BaseURL = placeholder, placeholder, "OZSUITE", url
	}
}

func (d *Demo) netgsm(c *netgsm.Config) {
	if url, ok := d.dryRun("netgsm", c.Usercode != "" && c.Password != ""); ok {
		c.Usercode, c.Password, c.Header, c.BaseURL = placeholder, placeholder, "OZSUITE", url
	}
}

func (d *Demo) paypal(c *paypal.Config) {
	creds := c.Credentials()
	if url, ok := d.dryRun("paypal", creds.ClientID != "" && creds.ClientSecret != ""); ok {
		c.Mode = "sandbox"
		c.Sandbox.ClientID, c.Sandbox.ClientSecret = placeholder, placeholder
		c.APIURL = url
	}
}

func (d *Demo) sendgrid(c *sendgrid.Config) {
	if url, ok := d.dryRun("sendgrid", c.APIKey != ""); ok {
		c.APIKey, c.BaseURL = "SG."+placeholder, url
	}
}

func (d *Demo) telegram(c *telegram.Config) {
	if url, ok := d.dryRun("telegram", c.Token != ""); ok {
		c.Token, c.BaseURL = "123456:"+placeholder, url
	}
}

func (d *Demo) twilio(c *twilio.Config) {
	live := c.AccountSID != "" && (c.AuthToken != "" || c.APIKeySID != "")
	if url, ok := d.dryRun("twilio", live); ok {
		c.AccountSID, c.AuthToken, c.From, c.BaseURL = "AC"+placeholder, placeholder, "+15005550006", url
		c.Enabled = true
	}
}

func (d *Demo) whatsapp(c *whatsapp.Config) {
	if url, ok := d.dryRun("whatsapp", c.AccessToken != "" && c.PhoneNumberID != ""); ok {
		c.AccessToken, c.PhoneNumberID, c.BaseURL = placeholder, "100000000000000", url
	}
}

// openai points the client at the recorder under /v1, as the public API has it.
// The package never fails at boot, so a missing key only needs a placeholder.
func (d *Demo) openai(c *openai.Config) {
	if url, ok := d.dryRun("openai", c.APIKey != ""); ok {
		c.APIKey, c.BaseURL = "sk-"+placeholder, url+"/v1"
	}
}

// geocoder asks only Nominatim, pointed at the recorder, unless a provider key
// or NOMINATIM_USER_AGENT is set. Results are not cached, so every lookup shows
// its request. With only NOMINATIM_USER_AGENT set, Nominatim is the only
// provider instead of the package's Google Maps and GeoPlugin default chain.
func (d *Demo) geocoder(c *geocoder.Config) {
	keys := c.GoogleMapsAPIKey != "" || c.MapboxAccessToken != "" || c.OpenCageAPIKey != "" ||
		c.HereAPIKey != "" || c.BingMapsAPIKey != ""
	live := keys || c.NominatimUserAgent != ""
	if live && !keys && slices.Equal(c.Providers, geocoder.DefaultProviders) {
		c.Providers = []string{geocoder.ProviderNominatim}
	}
	if url, ok := d.dryRun("geocoder", live); ok {
		c.Providers = []string{geocoder.ProviderNominatim}
		c.NominatimURL, c.NominatimUserAgent, c.NominatimMinInterval = url, "OzSuiteDemo/1.0 (dry-run)", -1
		c.Cache = false
	}
}
