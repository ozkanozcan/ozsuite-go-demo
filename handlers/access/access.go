// Package access shows Bouncer and Laratrust side by side.
package access

import (
	"context"
	"strings"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/bouncer"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/laratrust"
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"github.com/ozkanozcan/ozsuite-go-demo/handlers/access/policy"
	"github.com/ozkanozcan/ozsuite-go-demo/models"
)

// Row is one user of the matrix: roles and ability answers of both packages,
// in the order of Page.Abilities.
type Row struct {
	Name, Email    string
	BouncerRoles   []string
	LaratrustRoles []string
	Bouncer        []bool
	Laratrust      []bool
}

// Page is the data of the access view.
type Page struct {
	Abilities []string
	Rows      []Row
	// Agree is true when both packages give the same answers.
	Agree bool
}

// Show renders the matrix of users and abilities.
func Show(r *web.Request) *web.Response {
	page, err := BuildPage(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("access", page)
}

// BuildPage asks both packages whether each seeded user has each ability.
func BuildPage(ctx context.Context) (Page, error) {
	users, err := model.Query[models.User]().OrderBy("id").Get(ctx)
	if err != nil {
		return Page{}, err
	}
	page := Page{Abilities: policy.Abilities, Agree: true}
	for _, u := range users {
		row, err := buildRow(ctx, u)
		if err != nil {
			return Page{}, err
		}
		for i := range row.Bouncer {
			page.Agree = page.Agree && row.Bouncer[i] == row.Laratrust[i]
		}
		page.Rows = append(page.Rows, row)
	}

	return page, nil
}

func buildRow(ctx context.Context, u models.User) (Row, error) {
	row := Row{Name: u.Name, Email: u.Email}
	b := bouncer.From(ctx)
	lt := laratrust.From(ctx).User(laratrust.User(u.ID))

	var err error
	if row.BouncerRoles, err = b.RolesOf(ctx, policy.Entity(u.ID)); err != nil {
		return row, err
	}
	if row.LaratrustRoles, err = lt.Roles(ctx); err != nil {
		return row, err
	}
	for _, ability := range policy.Abilities {
		allowed, err := b.Can(ctx, policy.Entity(u.ID), ability)
		if err != nil {
			return row, err
		}
		row.Bouncer = append(row.Bouncer, allowed)

		able, err := lt.IsAbleTo(ctx, ability)
		if err != nil {
			return row, err
		}
		row.Laratrust = append(row.Laratrust, able)
	}

	return row, nil
}

// Member is the signed-in user of the middleware demo: a User that tells both
// packages who it is.
type Member models.User

// Member is a defined type, so it does not inherit User's methods: these keep it an auth.Authenticatable.
func (m Member) AuthIdentifier() string    { return models.User(m).AuthIdentifier() }
func (m Member) AuthPassword() string      { return models.User(m).AuthPassword() }
func (m Member) AuthRememberToken() string { return models.User(m).AuthRememberToken() }

// TableName keeps Member on the users table.
func (Member) TableName() string { return "users" }

// Entity makes Member a Bouncer authority.
func (m Member) Entity() bouncer.Entity { return policy.Entity(m.ID) }

// LaratrustSubject makes Member a Laratrust holder.
func (m Member) LaratrustSubject() laratrust.Subject { return laratrust.User(m.ID) }

// ActAs is a demo-only middleware that signs in the seeded user named by the
// as query parameter (an email), so the middleware routes can be tried
// without a login form. Without the parameter the visitor stays a guest.
func ActAs(r *web.Request, next web.Next) *web.Response {
	var member *Member
	if email := strings.TrimSpace(r.URL.Query().Get("as")); email != "" {
		if user, err := model.Query[models.User]().WhereEq("email", email).First(r); err == nil {
			m := Member(user)
			member = &m
		}
	}

	// A guest gets a Member guard without a user too, because the packages'
	// middleware reads the user as a Member.
	return next(r.WithContext(auth.WithUser(r.Context(), member)))
}

// Result is what a protected demo route answers.
type Result struct {
	Package string `json:"package"`
	Allowed string `json:"allowed"`
	User    string `json:"user"`
}

// BouncerDemo is behind bouncer.CanAbility.
func BouncerDemo(r *web.Request) *web.Response {
	return web.JSON(Result{"bouncer", policy.EditPosts, auth.User[Member](r).Email})
}

// LaratrustDemo is behind laratrust.Permission.
func LaratrustDemo(r *web.Request) *web.Response {
	return web.JSON(Result{"laratrust", policy.EditPosts, auth.User[Member](r).Email})
}
