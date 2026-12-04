package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

// Services holds the application itself, for the code that runs its commands
// in process, such as the reset of the public demo.
type Services struct {
	App *laravel.App
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{App: app}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
