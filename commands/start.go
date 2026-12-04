package commands

import (
	"context"
	"errors"

	"go.laravel.com/console"

	"github.com/ozkanozcan/ozsuite-go-demo/services"
)

// Start creates the database, migrates it fresh, seeds it and serves the
// application. It is the start command of the container, whose image has no
// shell to chain the two commands.
type Start struct{}

func (*Start) Name() string { return "demo:start" }
func (*Start) Description() string {
	return "Migrate the database fresh, seed it and start the server"
}

func (*Start) Run(ctx context.Context, c *console.Console) error {
	app := services.From(ctx).App
	if app == nil {
		return errors.New("the application is not available")
	}
	if err := app.Call(ctx, c, "migrate:fresh", "--seed", "--force"); err != nil {
		return err
	}

	return app.Call(ctx, c, "serve")
}
