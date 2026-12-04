package ozsuite

import (
	"github.com/ozkanozcan/ozsuite-go/laravelgo/iletimerkezi"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/mollie"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/mutlucell"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/netgsm"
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
// machine.

const placeholder = "dry-run"

func (d *Demo) dryRun(provider string, live bool) (string, bool) {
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
