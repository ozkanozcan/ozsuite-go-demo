package ozsuite

import (
	"context"
	"errors"
	"io"
	"slices"
	"time"

	"go.laravel.com/console"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/querycache"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/redirects"

	"github.com/ozkanozcan/ozsuite-go-demo/models"
	"github.com/ozkanozcan/ozsuite-go-demo/services"
)

// Reset gives the demo its first state back: the database is migrated fresh
// and seeded, and the query cache, the redirect rules added by visitors, the
// missing URLs and the recorded provider requests are forgotten. The public
// demo runs it every ResetEvery.
func Reset(ctx context.Context) error {
	app := services.From(ctx).App
	if app == nil {
		return errors.New("ozsuite: the application is not available to reset")
	}
	quiet := console.New(nil, io.Discard, io.Discard)
	if err := app.Call(ctx, quiet, "migrate:fresh", "--seed", "--force"); err != nil {
		return err
	}
	if _, err := querycache.FlushModel(ctx, models.Post{}); err != nil {
		return err
	}
	if _, err := querycache.FlushModel(ctx, models.Category{}); err != nil {
		return err
	}

	ResetRedirects(ctx)
	RedirectsFrom(ctx).Missing.Prune(time.Now().Add(time.Minute))
	DemoFrom(ctx).Recorder.Reset()

	return nil
}

// IsDemoRule reports whether from is one of the rules the demo starts with.
func IsDemoRule(from string) bool {
	return slices.ContainsFunc(demoRules, func(r redirects.Rule) bool { return r.From == from })
}

// DemoRuleCount is the number of rules the demo starts with.
func DemoRuleCount() int { return len(demoRules) }
