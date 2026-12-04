// Package developer shows the developer tools: seedgen, migrationgen,
// logviewer and logfake.
package developer

import (
	"errors"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/logviewer"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/migrationgen"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/seedgen"
)

// recentLines is how many log entries the page previews.
const recentLines = 6

type page struct {
	Seeder    seedgen.Seeder
	Migration string
	Logs      logs
}

// logs is what the page knows about the log viewer.
type logs struct {
	Enabled bool
	Path    string
	Dir     string
	Hint    string
	File    string
	Entries []logviewer.Entry
}

// Show renders the code the generators write for the posts table and the
// state of the log viewer.
func Show(r *web.Request) *web.Response {
	seeder, err := seedgen.FromDatabase(r, "posts",
		seedgen.ReadOptions{Exclude: []string{"body"}, OrderBy: "id", Max: 3},
		seedgen.Options{Package: "seeders"})
	if err != nil {
		return web.Fail(err)
	}

	migration, err := postsMigration(r)
	if err != nil {
		return web.Fail(err)
	}

	logs, err := logState(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("developer", page{Seeder: seeder, Migration: migration, Logs: logs})
}

// postsMigration generates the migration of the posts table from the live
// schema.
func postsMigration(r *web.Request) (string, error) {
	generated, err := migrationgen.Generate(r, db.From(r),
		migrationgen.IntrospectOptions{Tables: []string{"posts"}},
		migrationgen.Options{Date: time.Now().UTC(), Patterns: migrationgen.DefaultConfig().Patterns(), Package: "migrations"})
	if err != nil {
		return "", err
	}
	if len(generated.Files) == 0 {
		return "", errors.New("migrationgen generated no migration for the posts table")
	}

	return generated.Files[0].Contents, nil
}

// logState reads the newest log file the viewer sees. The routes of the
// viewer are off (and the page says so) outside the local and testing
// environments, unless LOGVIEWER_ENABLED is set.
func logState(r *web.Request) (logs, error) {
	cfg := laravel.ServicesOf[*logviewer.Package](r).Config()
	state := logs{Enabled: cfg.Enabled, Path: cfg.Path, Dir: cfg.Dir}

	viewer := logviewer.From(r)
	files, err := viewer.Files()
	if err != nil {
		return state, err
	}
	if len(files) == 0 {
		state.Hint = "No log file yet. Set LOG_CHANNEL=stderr,daily in .env, restart, and import a file or open an unknown URL."

		return state, nil
	}

	log, err := viewer.Read(files[0].Name)
	if err != nil {
		return state, err
	}
	state.File = files[0].Name
	state.Entries = log.Entries[:min(len(log.Entries), recentLines)]

	return state, nil
}
