package routes

import (
	"github.com/ozkanozcan/ozsuite-go-demo/models"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func Channels(channel *routing.Channels) {
	channel.Private("example-channel", func(r *web.Request, _ *models.User) (bool, error) {
		return true, nil
	})
}
