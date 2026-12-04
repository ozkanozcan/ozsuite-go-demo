package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/web"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/commands"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/database/migrations"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/database/schema"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/database/seeders"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/jobs"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/models"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/ozsuite"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/resources"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/routes"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: ozsuite.Install(),
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(web.MiddlewareFunc(ozsuite.SharePath))
		},
		Views:     resources.Views,
		ViewFuncs: ozsuite.ViewFuncs,

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands: commands.All,
		Schedule: commands.Schedule,
		Jobs:     jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}
