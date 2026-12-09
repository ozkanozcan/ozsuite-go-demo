// Package webpush serves the Web Push page: subscribe this browser, send it a
// test notification through the webpush channel, and unsubscribe.
package webpush

import (
	"errors"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strings"

	"go.laravel.com/notification"
	"go.laravel.com/web"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/webpush"

	"github.com/ozkanozcan/ozsuite-go-demo/models"
	"github.com/ozkanozcan/ozsuite-go-demo/notifications"
	"github.com/ozkanozcan/ozsuite-go-demo/ozsuite"
)

// VisitorKey is the session key that remembers who the visitor is.
const VisitorKey = "webpush_visitor"

// maxVisitorID keeps the id inside the integers a JSON number holds exactly,
// because the session stores it as JSON.
const maxVisitorID = 1 << 50

// publicMessage is what the page and the routes say in the public demo.
const publicMessage = "Subscribing and sending are disabled on the public demo: a push goes through the browser vendor's " +
	"push service, so nothing would stay on this server. Run the demo locally to try it."

// row is one subscription of the visitor, as the page lists it.
type row struct {
	ID       int64
	Endpoint string
	Encoding string
	Created  string
}

type page struct {
	// Public is true in the public demo, where subscribing and sending are off.
	Public bool
	// Configured is true when the VAPID keys are usable.
	Configured bool
	// Problem says why they are not, empty when Configured.
	Problem string
	// PublicKey is the VAPID public key the browser subscribes with.
	PublicKey string
	// Subject is the VAPID subject the push services see.
	Subject       string
	Subscriptions []row
}

// visitorOf returns the visitor of the session, and gives a new session a
// random key. A visitor is the owner of the subscriptions it makes.
func visitorOf(r *web.Request) models.Visitor {
	s := r.Session()
	if id, ok := s.Value[int64](VisitorKey); ok && id > 0 {
		return models.Visitor{ID: id}
	}
	id := rand.Int64N(maxVisitorID) + 1
	s.Put(VisitorKey, id)

	return models.Visitor{ID: id}
}

// Show renders the page. It stores nothing but the visitor's key in the session.
func Show(r *web.Request) *web.Response {
	visitor := visitorOf(r)
	p := page{Public: ozsuite.IsPublic(r), Subject: webpush.From(r).Config().Subject}

	client, err := webpush.From(r).Client()
	switch {
	case err == nil:
		p.Configured = true
		p.PublicKey = client.Keys().PublicKey()
	case errors.Is(err, webpush.ErrMissingVAPIDKeys):
		p.Problem = "VAPID_PUBLIC_KEY and VAPID_PRIVATE_KEY are not set."
	default:
		p.Problem = err.Error()
	}

	subs, err := webpush.PushSubscriptions(r, &visitor)
	if err != nil {
		return web.Fail(err)
	}
	for _, sub := range subs {
		encoding := "aes128gcm"
		if sub.ContentEncoding != nil {
			encoding = *sub.ContentEncoding
		}
		p.Subscriptions = append(p.Subscriptions, row{
			ID:       sub.ID,
			Endpoint: ozsuite.ShortEndpoint(sub.Endpoint),
			Encoding: encoding,
			Created:  sub.CreatedAt.Format("2006-01-02 15:04"),
		})
	}

	return web.View("webpush", p)
}

// subscribeForm is what PushSubscription.toJSON() of the browser holds, plus
// the content encoding the browser supports.
type subscribeForm struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256DH string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
	ContentEncoding string `json:"contentEncoding"`
}

type unsubscribeForm struct {
	Endpoint string `json:"endpoint"`
}

// refuse answers a request the page would not have made.
func refuse(status int, message string) *web.Response {
	return web.JSON(map[string]string{"error": message}).WithStatus(status)
}

// ready returns an answer when the request may not subscribe or send: the
// public demo, or keys that are not usable.
func ready(r *web.Request) *web.Response {
	if ozsuite.IsPublic(r) {
		return refuse(http.StatusForbidden, publicMessage)
	}
	if _, err := webpush.From(r).Client(); err != nil {
		return refuse(http.StatusConflict, "Web Push is not configured: "+err.Error())
	}

	return nil
}

// Subscribe stores the subscription of the browser for the visitor. An
// endpoint the visitor already has gets its keys updated.
func Subscribe(r *web.Request) *web.Response {
	if res := ready(r); res != nil {
		return res
	}
	var form subscribeForm
	if err := r.JSONInto(&form); err != nil {
		return web.Fail(err)
	}
	// Browsers only hand out https endpoints, and the server posts to this one.
	if u, err := url.Parse(strings.TrimSpace(form.Endpoint)); err != nil || u.Scheme != "https" || u.Host == "" {
		return web.Invalid("endpoint", "The endpoint must be an https URL.")
	}

	visitor := visitorOf(r)
	sub, err := webpush.UpdatePushSubscription(r, &visitor, form.Endpoint, form.Keys.P256DH, form.Keys.Auth, form.ContentEncoding)
	if err != nil {
		return web.Invalid("endpoint", err.Error())
	}

	return web.Created(map[string]any{"id": sub.ID, "endpoint": ozsuite.ShortEndpoint(sub.Endpoint)})
}

// Unsubscribe deletes the visitor's subscription with the endpoint.
func Unsubscribe(r *web.Request) *web.Response {
	if ozsuite.IsPublic(r) {
		return refuse(http.StatusForbidden, publicMessage)
	}
	var form unsubscribeForm
	if err := r.JSONInto(&form); err != nil {
		return web.Fail(err)
	}

	visitor := visitorOf(r)
	if err := webpush.DeletePushSubscription(r, &visitor, strings.TrimSpace(form.Endpoint)); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// Send sends the test notification to every subscription of the visitor
// through the webpush channel and answers what each push service said.
func Send(r *web.Request) *web.Response {
	if res := ready(r); res != nil {
		return res
	}
	visitor := visitorOf(r)
	subs, err := webpush.PushSubscriptions(r, &visitor)
	if err != nil {
		return web.Fail(err)
	}
	if len(subs) == 0 {
		return refuse(http.StatusUnprocessableEntity, "This visitor has no subscription yet: subscribe this browser first.")
	}

	req, results := ozsuite.WithPushResults(r.Context())
	demo := notifications.PushDemo{
		Title: "OzSuite Go demo",
		Body:  "This notification came through the webpush channel.",
		URL:   "/webpush",
	}
	to := notification.Routes{webpush.ChannelName: visitor.WebPushRoute()}
	if err := notification.Send(req, demo, to); err != nil {
		return refuse(http.StatusBadGateway, err.Error())
	}

	return web.JSON(map[string]any{"results": results.All()})
}
