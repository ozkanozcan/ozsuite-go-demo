package models

import "github.com/ozkanozcan/ozsuite-go/laravelgo/webpush"

// Visitor is the notifiable of the Web Push page: the demo has no sign-in, so a
// visitor is the random key that their session remembers. Nothing is stored
// for it except the push subscriptions that name it as their owner, so it has
// no table.
type Visitor struct {
	ID int64
}

// WebPushRoute makes Visitor a webpush.Notifiable. Its morph name is "visitor".
func (v Visitor) WebPushRoute() webpush.Route { return webpush.RouteFor(&v) }
