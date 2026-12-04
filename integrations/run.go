// Package integrations holds what the Payments and APIs page and the
// Notifications page share: running one provider call and capturing the HTTP
// request that the package sent to the dry-run recorder.
package integrations

import (
	"context"
	"time"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/ozsuite"
)

// Fact is one labelled value of a parsed result.
type Fact struct {
	Label string
	Value string
}

// Run is the outcome of one provider call, ready for a view.
type Run struct {
	Provider string
	// Live is true when real credentials are set in .env: the call really
	// reached the provider and there is no recorded request to show.
	Live bool
	// Facts is the parsed answer of the package.
	Facts []Fact
	// Error is the failure message, empty on success.
	Error string
	// Requests are the HTTP requests the package sent to the recorder during
	// the call, oldest first. Always empty for a live provider.
	Requests []ozsuite.Exchange
}

// OK reports whether the call succeeded.
func (r *Run) OK() bool { return r.Error == "" }

// Do runs call, which talks to provider through its package, and captures what
// the package sent to the dry-run recorder meanwhile. It never reaches a real
// provider unless provider is live, that is, its credentials are in .env.
func Do(ctx context.Context, provider string, call func() ([]Fact, error)) *Run {
	demo := ozsuite.DemoFrom(ctx)
	run := &Run{Provider: provider, Live: demo.Live(provider)}

	start := time.Now()
	facts, err := call()
	run.Facts = facts
	if err != nil {
		run.Error = err.Error()
	}

	if !run.Live {
		exchanges := demo.Recorder.Exchanges(provider)
		for i := len(exchanges) - 1; i >= 0; i-- {
			if !exchanges[i].At.Before(start) {
				run.Requests = append(run.Requests, exchanges[i])
			}
		}
	}

	return run
}
