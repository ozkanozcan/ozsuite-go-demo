package feature_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/ozsuite"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/tests"
)

// credentials lists every variable that makes a provider live. The tests clear
// them so a developer's .env never turns a test into a real call.
var credentials = []string{
	"MOLLIE_KEY", "MOLLIE_API_URL",
	"PAYPAL_SANDBOX_CLIENT_ID", "PAYPAL_SANDBOX_CLIENT_SECRET", "PAYPAL_LIVE_CLIENT_ID", "PAYPAL_LIVE_CLIENT_SECRET", "PAYPAL_API_URL",
	"OPENAI_API_KEY", "OPENAI_BASE_URL",
	"GOOGLE_MAPS_API_KEY", "MAPBOX_ACCESS_TOKEN", "OPENCAGE_API_KEY", "HERE_API_KEY", "BING_MAPS_API_KEY", "NOMINATIM_USER_AGENT", "GEOCODER_PROVIDERS",
	"TELEGRAM_BOT_TOKEN", "TELEGRAM_API_URL",
	"WHATSAPP_ACCESS_TOKEN", "WHATSAPP_PHONE_NUMBER_ID", "WHATSAPP_API_URL",
	"TWILIO_ACCOUNT_SID", "TWILIO_AUTH_TOKEN", "TWILIO_USERNAME", "TWILIO_PASSWORD", "TWILIO_API_URL",
	"NETGSM_USERCODE", "NETGSM_PASSWORD", "NETGSM_API_URL",
	"ILETIMERKEZI_KEY", "ILETIMERKEZI_HASH", "ILETIMERKEZI_API_URL",
	"MUTLUCELL_USERNAME", "MUTLUCELL_PASSWORD", "MUTLUCELL_API_URL",
	"SENDGRID_API_KEY", "SENDGRID_ENDPOINT",
}

// integrationsClient builds the app with no provider credentials, plus extra
// variables.
func integrationsClient(t *testing.T, extra map[string]string) *laraveltest.Client {
	env := map[string]string{}
	for _, name := range credentials {
		env[name] = ""
	}
	for name, value := range extra {
		env[name] = value
	}

	return tests.New(t, laraveltest.Env(env))
}

func recorderOf(c *laraveltest.Client) *ozsuite.Recorder {
	return ozsuite.DemoFrom(c.Context()).Recorder
}

// lastRequest returns the newest request the provider received on the recorder.
func lastRequest(t *testing.T, c *laraveltest.Client, provider string) ozsuite.Exchange {
	t.Helper()
	exchange, ok := recorderOf(c).Last(provider)
	if !ok {
		t.Fatalf("the recorder got no request for %s", provider)
	}

	return exchange
}

func jsonBody(t *testing.T, exchange ozsuite.Exchange) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal([]byte(exchange.Body), &body); err != nil {
		t.Fatalf("the body is not a JSON object: %v\n%s", err, exchange.Body)
	}

	return body
}

func TestIntegrationPagesSendNothingOnGet(t *testing.T) {
	c := integrationsClient(t, nil)
	c.Get("/payments").AssertOK().AssertSee("dry-run").AssertDontSee("badge live")
	c.Get("/notifications").AssertOK().AssertSee("Nothing is sent by default")

	for _, provider := range []string{"mollie", "paypal", "openai", "geocoder", "telegram", "whatsapp", "twilio", "netgsm", "iletimerkezi", "mutlucell", "sendgrid"} {
		if got := recorderOf(c).Exchanges(provider); len(got) != 0 {
			t.Errorf("%s received %d requests from a GET", provider, len(got))
		}
	}
}

func TestMollieCreatesAPayment(t *testing.T) {
	c := integrationsClient(t, nil)
	c.Post("/payments", url.Values{
		"provider":     {"mollie"},
		"amount":       {"10.00"},
		"description":  {"Order 42"},
		"redirect_url": {"https://shop.example/return"},
	}).AssertOK().AssertSee("tr_DryRun123").AssertSee("select-method/DryRun123")

	req := lastRequest(t, c, "mollie")
	if req.Method != http.MethodPost || req.Path != "/v2/payments" {
		t.Fatalf("request = %s %s, want POST /v2/payments", req.Method, req.Path)
	}
	body := jsonBody(t, req)
	amount, _ := body["amount"].(map[string]any)
	if amount["currency"] != "EUR" || amount["value"] != "10.00" {
		t.Errorf("amount = %v, want 10.00 EUR", amount)
	}
	if body["description"] != "Order 42" || body["redirectUrl"] != "https://shop.example/return" {
		t.Errorf("body = %v", body)
	}
	if got := req.Headers["Authorization"]; got != "Bearer [redacted]" {
		t.Errorf("Authorization = %q, want it redacted", got)
	}
}

func TestPayPalCreatesAnOrderAfterFetchingAToken(t *testing.T) {
	c := integrationsClient(t, nil)
	c.Post("/payments", url.Values{"provider": {"paypal"}, "amount": {"10.00"}}).
		AssertOK().AssertSee("5O190127TN364715T").AssertSee("checkoutnow")

	token := recorderOf(c).Exchanges("paypal")[1]
	if token.Method != http.MethodPost || token.Path != "/v1/oauth2/token" || !strings.Contains(token.Body, "grant_type=client_credentials") {
		t.Errorf("first request = %s %s %q, want the OAuth token call", token.Method, token.Path, token.Body)
	}

	order := lastRequest(t, c, "paypal")
	if order.Method != http.MethodPost || order.Path != "/v2/checkout/orders" {
		t.Fatalf("request = %s %s, want POST /v2/checkout/orders", order.Method, order.Path)
	}
	body := jsonBody(t, order)
	units, _ := body["purchase_units"].([]any)
	if body["intent"] != "CAPTURE" || len(units) != 1 {
		t.Fatalf("body = %v", body)
	}
	amount, _ := units[0].(map[string]any)["amount"].(map[string]any)
	if amount["currency_code"] != "USD" || amount["value"] != "10.00" {
		t.Errorf("amount = %v, want 10.00 USD", amount)
	}
}

func TestOpenAISendsAResponsesRequest(t *testing.T) {
	c := integrationsClient(t, nil)
	c.Post("/payments", url.Values{"provider": {"openai"}, "prompt": {"Summarize this post"}, "model": {"gpt-5"}}).
		AssertOK().AssertSee("resp_dryrun").AssertSee("dry-run recorder instead of a model")

	req := lastRequest(t, c, "openai")
	if req.Method != http.MethodPost || req.Path != "/v1/responses" {
		t.Fatalf("request = %s %s, want POST /v1/responses", req.Method, req.Path)
	}
	if body := jsonBody(t, req); body["model"] != "gpt-5" || body["input"] != "Summarize this post" {
		t.Errorf("body = %v", body)
	}
}

func TestGeocoderGeocodesAndReverseGeocodesThroughTheRecorder(t *testing.T) {
	c := integrationsClient(t, nil)

	c.Post("/payments", url.Values{"provider": {"geocoder"}, "mode": {"geocode"}, "query": {"Istanbul"}}).
		AssertOK().AssertSee("Istanbul, Marmara Region").AssertSee("41.0082, 28.9784")
	search := lastRequest(t, c, "geocoder")
	if search.Method != http.MethodGet || search.Path != "/search" || !strings.Contains(search.Query, "q=Istanbul") {
		t.Errorf("request = %s %s?%s, want GET /search?q=Istanbul", search.Method, search.Path, search.Query)
	}

	c.Post("/payments", url.Values{"provider": {"geocoder"}, "mode": {"reverse"}, "latitude": {"41.0082"}, "longitude": {"28.9784"}}).
		AssertOK().AssertSee("Sultanahmet")
	reverse := lastRequest(t, c, "geocoder")
	if reverse.Path != "/reverse" || !strings.Contains(reverse.Query, "lat=41.0082") || !strings.Contains(reverse.Query, "lon=28.9784") {
		t.Errorf("request = %s?%s, want /reverse with the coordinates", reverse.Path, reverse.Query)
	}

	c.Post("/payments", url.Values{"provider": {"geocoder"}, "mode": {"reverse"}, "latitude": {"north"}}).
		AssertOK().AssertSee("is not a number")
}

func TestEachNotificationChannelSendsItsProviderRequest(t *testing.T) {
	cases := []struct {
		channel, recipient string
		path               string
		wantBody           []string
	}{
		{"telegram", "123456789", "/bot123456:dry-run/sendMessage", []string{`"chat_id": 123456789`, `"text": "Hello channel"`}},
		{"whatsapp", "+905320000000", "/100000000000000/messages", []string{`"to": "+905320000000"`, `"body": "Hello channel"`}},
		{"twilio", "+15558675309", "/2010-04-01/Accounts/ACdry-run/Messages.json", []string{"Body=Hello+channel", "To=%2B15558675309"}},
		{"netgsm", "05320000000", "/sms/rest/v2/send", []string{`"msg": "Hello channel"`, `"no": "5320000000"`}},
		{"iletimerkezi", "05320000000", "/v1/send-sms/json", []string{`"text": "Hello channel"`, "905320000000"}},
		{"mutlucell", "05320000000", "/smsgw-ws/sndblkex", []string{"<metin>Hello channel</metin>", "<nums>905320000000</nums>"}},
	}

	c := integrationsClient(t, nil)
	for _, tc := range cases {
		t.Run(tc.channel, func(t *testing.T) {
			c.Post("/notifications", url.Values{"channel": {tc.channel}, "recipient": {tc.recipient}, "text": {"Hello channel"}}).
				AssertOK().AssertSee("sent through notification.Send").AssertSee("dry-run")

			req := lastRequest(t, c, tc.channel)
			if req.Method != http.MethodPost || req.Path != tc.path {
				t.Fatalf("request = %s %s, want POST %s", req.Method, req.Path, tc.path)
			}
			body := req.PrettyBody()
			if tc.channel == "twilio" || tc.channel == "mutlucell" {
				body = req.Body
			}
			for _, want := range tc.wantBody {
				if !strings.Contains(body, want) {
					t.Errorf("body lacks %q:\n%s", want, body)
				}
			}
		})
	}
}

func TestAnUnknownChannelSendsNothing(t *testing.T) {
	c := integrationsClient(t, nil)
	c.Post("/notifications", url.Values{"channel": {"pigeon"}, "text": {"coo"}})

	for _, channel := range []string{"telegram", "whatsapp", "twilio", "netgsm", "iletimerkezi", "mutlucell"} {
		if got := recorderOf(c).Exchanges(channel); len(got) != 0 {
			t.Errorf("%s received a request", channel)
		}
	}
}

func TestSendGridMailerSendsTheMailSendRequest(t *testing.T) {
	c := integrationsClient(t, nil)
	c.Post("/notifications/mail", url.Values{"to": {"taylor@example.com"}, "subject": {"Welcome"}, "body": {"Hi Taylor"}}).
		AssertOK().AssertSee("Welcome")

	req := lastRequest(t, c, "sendgrid")
	if req.Method != http.MethodPost || req.Path != "/v3/mail/send" {
		t.Fatalf("request = %s %s, want POST /v3/mail/send", req.Method, req.Path)
	}
	if got := req.Headers["Authorization"]; got != "Bearer [redacted]" {
		t.Errorf("Authorization = %q, want it redacted", got)
	}
	body := jsonBody(t, req)
	personalizations, _ := body["personalizations"].([]any)
	if body["subject"] != "Welcome" || len(personalizations) != 1 {
		t.Fatalf("body = %v", body)
	}
	to, _ := personalizations[0].(map[string]any)["to"].([]any)
	if len(to) != 1 || to[0].(map[string]any)["email"] != "taylor@example.com" {
		t.Errorf("recipients = %v, want taylor@example.com", to)
	}
	if !strings.Contains(req.Body, "Hi Taylor") {
		t.Errorf("body lacks the text: %s", req.Body)
	}
}

func TestTheStatusTableListsTheVariablesOfEveryProvider(t *testing.T) {
	page := integrationsClient(t, nil).Get("/notifications").AssertOK()
	for _, name := range []string{
		"TELEGRAM_BOT_TOKEN", "WHATSAPP_ACCESS_TOKEN", "TWILIO_AUTH_TOKEN", "NETGSM_USERCODE",
		"ILETIMERKEZI_KEY", "MUTLUCELL_USERNAME", "SENDGRID_API_KEY",
	} {
		page.AssertSee(name)
	}
}

// A provider with credentials really sends. Here "real" is an httptest server
// that MOLLIE_API_URL points at, so the recorder stays empty and the page says
// the payment was sent live.
func TestAProviderWithCredentialsSendsForReal(t *testing.T) {
	var got struct {
		method, path, auth string
	}
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.method, got.path, got.auth = r.Method, r.URL.Path, r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"tr_real","status":"open","mode":"test","_links":{"checkout":{"href":"https://pay.example/real"}}}`))
	}))
	defer provider.Close()

	c := integrationsClient(t, map[string]string{"MOLLIE_KEY": "test_realkey1234567890", "MOLLIE_API_URL": provider.URL})
	c.Get("/payments").AssertOK().AssertSee("badge live")
	if got.path != "" {
		t.Fatal("the page sent a request on GET")
	}

	c.Post("/payments", url.Values{"provider": {"mollie"}}).AssertOK().AssertSee("tr_real").AssertSee("Sent for real")
	if got.method != http.MethodPost || got.path != "/v2/payments" || got.auth != "Bearer test_realkey1234567890" {
		t.Errorf("provider got %s %s with %q", got.method, got.path, got.auth)
	}
	if n := len(recorderOf(c).Exchanges("mollie")); n != 0 {
		t.Errorf("the recorder got %d requests of a live provider", n)
	}
}
