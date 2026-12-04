// Package policy defines the roles and abilities of the Access page once, for
// both packages: the seeder writes them and the page reads them back.
//
// Bouncer calls them abilities and Laratrust calls them permissions; the demo
// gives both the same names so one matrix can compare them.
package policy

import (
	"context"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/bouncer"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/laratrust"
	"go.laravel.com/model"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/models"
)

// UserKind is the model kind of a user in both packages' tables.
const UserKind = "users"

// The abilities of the demo.
const (
	ViewPosts   = "posts.view"
	EditPosts   = "posts.edit"
	DeletePosts = "posts.delete"
	ManageUsers = "users.manage"
)

// Abilities lists the abilities in the order the matrix shows them.
var Abilities = []string{ViewPosts, EditPosts, DeletePosts, ManageUsers}

// The abilities of the editor and the reader. The admin gets every ability.
var (
	EditorAbilities = []string{ViewPosts, EditPosts}
	ReaderAbilities = []string{ViewPosts}
)

// RoleOf is the role of each seeded user, by email.
var (
	RoleOf = map[string]string{
		"admin@example.com":  "admin",
		"editor@example.com": "editor",
		"reader@example.com": "reader",
	}
)

// Entity is the user as Bouncer sees it.
func Entity(id int64) bouncer.Entity { return bouncer.NewEntity(UserKind, id) }

// Seed writes the roles and abilities of both packages and gives each seeded
// user a role. Run it after the users seeder; it can run again safely.
func Seed(ctx context.Context) error {
	users, err := model.Query[models.User]().Get(ctx)
	if err != nil {
		return err
	}
	if err := seedBouncer(ctx, users); err != nil {
		return err
	}

	return seedLaratrust(ctx, users)
}

func seedBouncer(ctx context.Context, users []models.User) error {
	b := bouncer.From(ctx)
	if err := b.Allow("admin").Everything(ctx); err != nil {
		return err
	}
	if err := b.Allow("editor").To(ctx, toAny(EditorAbilities)...); err != nil {
		return err
	}
	if err := b.Allow("reader").To(ctx, toAny(ReaderAbilities)...); err != nil {
		return err
	}
	for _, u := range users {
		if role, ok := RoleOf[u.Email]; ok {
			if err := b.Assign(role).To(ctx, Entity(u.ID)); err != nil {
				return err
			}
		}
	}

	return nil
}

func seedLaratrust(ctx context.Context, users []models.User) error {
	lt := laratrust.From(ctx)
	for _, name := range Abilities {
		if _, err := lt.FirstOrCreate(ctx, laratrust.KindPermission, laratrust.NewRecord{Name: name, DisplayName: name}); err != nil {
			return err
		}
	}
	grants := map[string][]string{"admin": Abilities, "editor": EditorAbilities, "reader": ReaderAbilities}
	for name, permissions := range grants {
		if _, err := lt.FirstOrCreate(ctx, laratrust.KindRole, laratrust.NewRecord{Name: name, DisplayName: name}); err != nil {
			return err
		}
		role, err := lt.Role(ctx, name)
		if err != nil {
			return err
		}
		if err := role.SyncPermissions(ctx, toAny(permissions)...); err != nil {
			return err
		}
	}
	for _, u := range users {
		if role, ok := RoleOf[u.Email]; ok {
			if err := lt.User(laratrust.User(u.ID)).SyncRoles(ctx, role); err != nil {
				return err
			}
		}
	}

	return nil
}

func toAny(names []string) []any {
	out := make([]any, len(names))
	for i, n := range names {
		out[i] = n
	}

	return out
}
