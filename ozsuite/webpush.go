package ozsuite

import (
	"context"
	"net/url"
	"sync"

	laravel "go.laravel.com"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/webpush"
)

// PushResult is what one push service answered for one subscription of a
// notification the Web Push page sent.
type PushResult struct {
	// Subscription is the id of the stored subscription.
	Subscription int64 `json:"subscription"`
	// Endpoint is the endpoint of the subscription, shortened: the full URL is
	// a secret that lets anyone push to the browser.
	Endpoint string `json:"endpoint"`
	// Sent is true when the push service accepted the message.
	Sent bool `json:"sent"`
	// Status is the HTTP status of the push service, 0 when it was not reached.
	Status int `json:"status"`
	// Expired is true when the service reported the subscription gone and the
	// package deleted it.
	Expired bool `json:"expired"`
	// Error says what went wrong, empty when Sent.
	Error string `json:"error,omitempty"`
}

// PushResults collects the PushResult of every subscription a notification
// reached, while it is sent through a context from WithPushResults.
type PushResults struct {
	mu      sync.Mutex
	results []PushResult
}

type pushResultsKey struct{}

// WithPushResults returns a context that collects the delivery events of the
// webpush channel, and the collector to read them from. Send the notification
// with notification.Send, not Queue: a queued job does not carry the context.
func WithPushResults(ctx context.Context) (context.Context, *PushResults) {
	collector := &PushResults{}

	return context.WithValue(ctx, pushResultsKey{}, collector), collector
}

// All returns the results collected so far, in the order of delivery.
func (c *PushResults) All() []PushResult {
	c.mu.Lock()
	defer c.mu.Unlock()

	return append([]PushResult(nil), c.results...)
}

func (c *PushResults) add(result PushResult) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.results = append(c.results, result)
}

// pushResultsPackage listens to the events of the webpush package and hands them
// to the collector of the context, when it carries one.
type pushResultsPackage struct{}

func (pushResultsPackage) Register(app *laravel.Registrar) error {
	app.Listeners(
		laravel.Listen(func(ctx context.Context, e webpush.NotificationSent) error {
			record(ctx, e.Subscription, e.Report, true)
			return nil
		}),
		laravel.Listen(func(ctx context.Context, e webpush.NotificationFailed) error {
			record(ctx, e.Subscription, e.Report, false)
			return nil
		}),
	)

	return nil
}

func record(ctx context.Context, sub webpush.PushSubscription, report webpush.Report, sent bool) {
	collector, ok := ctx.Value(pushResultsKey{}).(*PushResults)
	if !ok {
		return
	}
	result := PushResult{
		Subscription: sub.ID,
		Endpoint:     ShortEndpoint(sub.Endpoint),
		Sent:         sent,
		Status:       report.Status,
		Expired:      report.Expired(),
	}
	if report.Err != nil {
		result.Error = report.Err.Error()
	}
	collector.add(result)
}

// ShortEndpoint shows where a push endpoint points without its secret path:
// the host and the last six characters.
func ShortEndpoint(endpoint string) string {
	host := "unknown host"
	if u, err := url.Parse(endpoint); err == nil && u.Host != "" {
		host = u.Host
	}
	tail := endpoint
	if runes := []rune(tail); len(runes) > 6 {
		tail = string(runes[len(runes)-6:])
	}

	return host + "/..." + tail
}
