package routes

import (
	"github.com/ozkanozcan/ozsuite-go/laravelgo/bouncer"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/laratrust"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/access"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/access/policy"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/graphql"
	"github.com/ozkanozcan/ozsuite-laravel-go-demo/handlers/visitor"
)

func peopleRoutes(route *routing.Router) {
	route.Get("/visitor", visitor.Show)
	route.Get("/visitor/avatar.svg", visitor.AvatarSVG)
	route.Get("/visitor/avatar.png", visitor.AvatarPNG)

	route.Get("/access", access.Show)
	actAs := web.MiddlewareFunc(access.ActAs)
	demo := "/access/demo"
	route.Prefix(demo).Middleware(actAs, bouncer.CanAbility[access.Member]{Ability: policy.EditPosts}).
		Get("/bouncer", access.BouncerDemo)
	route.Prefix(demo).Middleware(actAs, laratrust.Permission[access.Member](policy.EditPosts)).
		Get("/laratrust", access.LaratrustDemo)

	route.Get("/graphql-examples", graphql.Show)
}
