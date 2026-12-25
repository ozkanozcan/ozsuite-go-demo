package notifications

import (
	"context"

	"go.laravel.com/notification"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/webpush"
)

// PushDemo is the test notification of the Web Push page. It is sent on
// demand to the webpush route of a visitor.
type PushDemo struct {
	Title string
	Body  string
	// URL is the page the notification opens when it is clicked.
	URL string
}

// Messages builds the webpush message. The recipient is not set here: the
// channel looks up the subscriptions of the route it is sent to.
func (n PushDemo) Messages(context.Context, notification.Routes) (notification.Messages, error) {
	message := webpush.NewMessage().
		WithTitle(n.Title).
		WithBody(n.Body).
		WithData(map[string]any{"url": n.URL}).
		WithTTL(60)

	return notification.Messages{Channels: []any{message}}, nil
}
