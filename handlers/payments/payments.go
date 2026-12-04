// Package payments serves the Payments and APIs page: Mollie, PayPal, OpenAI
// and the geocoder, each run through its package.
package payments

import (
	"fmt"
	"strconv"

	"go.laravel.com/web"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/geocoder"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/mollie"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/openai"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/paypal"

	"github.com/ozkanozcan/ozsuite-go-demo/integrations"
	"github.com/ozkanozcan/ozsuite-go-demo/ozsuite"
)

// form is the posted input of every card. A field the visitor left empty
// takes the default of the card.
type form struct {
	Provider    string `json:"provider"`
	Amount      string `json:"amount"`
	Description string `json:"description"`
	RedirectURL string `json:"redirect_url"`
	Prompt      string `json:"prompt"`
	Model       string `json:"model"`
	Mode        string `json:"mode"`
	Query       string `json:"query"`
	Latitude    string `json:"latitude"`
	Longitude   string `json:"longitude"`
}

type page struct {
	Form form
	// Live tells per provider whether real credentials are set in .env.
	Live map[string]bool
	// Run is the outcome of the card that was just submitted, nil otherwise.
	Mollie, PayPal, OpenAI, Geocoder *integrations.Run
}

var providers = []string{"mollie", "paypal", "openai", "geocoder"}

func defaults(r *web.Request) form {
	return form{
		Amount:      "10.00",
		Description: "OzSuite demo payment",
		RedirectURL: r.Root() + "/payments",
		Prompt:      "Summarize this post: Laravel Go ships with first-class notifications, mail and queues.",
		Model:       "gpt-5",
		Query:       "Istanbul",
		Latitude:    "41.0082",
		Longitude:   "28.9784",
	}
}

func newPage(r *web.Request, f form) page {
	live := map[string]bool{}
	demo := ozsuite.DemoFrom(r)
	for _, name := range providers {
		live[name] = demo.Live(name)
	}

	return page{Form: f, Live: live}
}

// Show renders the four cards. It sends nothing.
func Show(r *web.Request) *web.Response {
	return web.View("payments", newPage(r, defaults(r)))
}

// Store runs the card that was submitted and renders the page with its result.
// A provider without credentials answers from the dry-run recorder.
func Store(r *web.Request) *web.Response {
	in, err := r.Bind[form]()
	if err != nil {
		return web.Fail(err)
	}
	if res := ozsuite.TooLong(r, 500, map[string]string{
		"provider": in.Provider, "amount": in.Amount, "description": in.Description, "redirect_url": in.RedirectURL,
		"prompt": in.Prompt, "model": in.Model, "mode": in.Mode, "query": in.Query,
		"latitude": in.Latitude, "longitude": in.Longitude,
	}); res != nil {
		return res
	}
	f := withDefaults(in, defaults(r))
	p := newPage(r, f)

	switch f.Provider {
	case "mollie":
		p.Mollie = integrations.Do(r, "mollie", func() ([]integrations.Fact, error) { return createPayment(r, f) })
	case "paypal":
		p.PayPal = integrations.Do(r, "paypal", func() ([]integrations.Fact, error) { return createOrder(r, f) })
	case "openai":
		p.OpenAI = integrations.Do(r, "openai", func() ([]integrations.Fact, error) { return respond(r, f) })
	case "geocoder":
		p.Geocoder = integrations.Do(r, "geocoder", func() ([]integrations.Fact, error) { return lookup(r, f) })
	default:
		return web.Invalid("provider", "Choose one of the cards.")
	}

	return web.View("payments", p)
}

func withDefaults(in, fallback form) form {
	for _, field := range []struct{ got, def *string }{
		{&in.Amount, &fallback.Amount},
		{&in.Description, &fallback.Description},
		{&in.RedirectURL, &fallback.RedirectURL},
		{&in.Prompt, &fallback.Prompt},
		{&in.Model, &fallback.Model},
		{&in.Query, &fallback.Query},
		{&in.Latitude, &fallback.Latitude},
		{&in.Longitude, &fallback.Longitude},
	} {
		if *field.got == "" {
			*field.got = *field.def
		}
	}

	return in
}

func createPayment(r *web.Request, f form) ([]integrations.Fact, error) {
	payment, err := mollie.From(r).CreatePayment(r, mollie.CreatePayment{
		Amount:      mollie.NewAmount("EUR", f.Amount),
		Description: f.Description,
		RedirectURL: f.RedirectURL,
	})
	if err != nil {
		return nil, err
	}

	return []integrations.Fact{
		{Label: "Payment id", Value: payment.ID},
		{Label: "Status", Value: payment.Status},
		{Label: "Mode", Value: payment.Mode},
		{Label: "Checkout URL", Value: payment.CheckoutURL()},
	}, nil
}

func createOrder(r *web.Request, f form) ([]integrations.Fact, error) {
	amount, err := paypal.NewMoney(f.Amount, "USD")
	if err != nil {
		return nil, err
	}
	order, err := paypal.From(r).CreateOrder(r, paypal.CaptureOrderRequest().AddPurchaseUnit(paypal.NewPurchaseUnit(amount)))
	if err != nil {
		return nil, err
	}

	return []integrations.Fact{
		{Label: "Order id", Value: order.ID},
		{Label: "Status", Value: order.Status},
		{Label: "Approve URL", Value: order.ApproveLink()},
	}, nil
}

func respond(r *web.Request, f form) ([]integrations.Fact, error) {
	client, err := openai.From(r)
	if err != nil {
		return nil, err
	}
	response, err := client.Responses().Create(r, openai.ResponseRequest{Model: f.Model, Input: f.Prompt})
	if err != nil {
		return nil, err
	}

	return []integrations.Fact{
		{Label: "Response id", Value: response.ID},
		{Label: "Status", Value: response.Status},
		{Label: "Output text", Value: response.OutputText()},
	}, nil
}

func lookup(r *web.Request, f form) ([]integrations.Fact, error) {
	var (
		results geocoder.Results
		err     error
	)
	if f.Mode == "reverse" {
		lat, lon, perr := coordinates(f)
		if perr != nil {
			return nil, perr
		}
		results, err = geocoder.Reverse(r, lat, lon)
	} else {
		results, err = geocoder.Geocode(r, f.Query)
	}
	if err != nil {
		return nil, err
	}
	best, ok := results.First()
	if !ok {
		return nil, fmt.Errorf("no result")
	}

	facts := []integrations.Fact{
		{Label: "Provider", Value: best.ProvidedBy},
		{Label: "Address", Value: best.FormattedAddress},
	}
	if c := best.Coordinates; c != nil {
		facts = append(facts, integrations.Fact{Label: "Coordinates", Value: fmt.Sprintf("%.4f, %.4f", c.Latitude, c.Longitude)})
	}

	return facts, nil
}

func coordinates(f form) (lat, lon float64, err error) {
	if lat, err = strconv.ParseFloat(f.Latitude, 64); err != nil {
		return 0, 0, fmt.Errorf("latitude %q is not a number", f.Latitude)
	}
	if lon, err = strconv.ParseFloat(f.Longitude, 64); err != nil {
		return 0, 0, fmt.Errorf("longitude %q is not a number", f.Longitude)
	}

	return lat, lon, nil
}
