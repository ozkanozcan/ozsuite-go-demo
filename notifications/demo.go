// Package notifications holds the demo notification and email that the
// Notifications page sends through the OzSuite channels and the SendGrid mailer.
package notifications

import (
	"context"
	"fmt"

	"go.laravel.com/mail"
	"go.laravel.com/notification"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/iletimerkezi"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/mutlucell"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/netgsm"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/telegram"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/twilio"
	"github.com/ozkanozcan/ozsuite-go/laravelgo/whatsapp"
)

// Channels lists the channel names the demo notification can build a message
// for, in the order the page shows them.
var Channels = []string{
	telegram.ChannelName,
	whatsapp.ChannelName,
	twilio.ChannelName,
	netgsm.ChannelName,
	iletimerkezi.ChannelName,
	mutlucell.ChannelName,
}

// Demo is a short text for one channel. It is sent on demand to a
// notification.Routes that names the recipient of that channel only.
type Demo struct {
	Channel string
	Text    string
}

// Messages builds the message of the package channel that d names. The
// recipient is not set here: the channel takes it from the route.
func (d Demo) Messages(context.Context, notification.Routes) (notification.Messages, error) {
	var message any
	switch d.Channel {
	case telegram.ChannelName:
		message = telegram.NewMessage(d.Text)
	case whatsapp.ChannelName:
		message = whatsapp.NewTextMessage(d.Text)
	case twilio.ChannelName:
		message = twilio.Message{Body: d.Text}
	case netgsm.ChannelName:
		message = netgsm.Message{Text: d.Text}
	case iletimerkezi.ChannelName:
		message = iletimerkezi.Message{Text: d.Text}
	case mutlucell.ChannelName:
		message = mutlucell.Message{Text: d.Text}
	default:
		return notification.Messages{}, fmt.Errorf("unknown channel %q", d.Channel)
	}

	return notification.Messages{Channels: []any{message}}, nil
}

// Mail is a plain-text demo email.
type Mail struct {
	Subject string
	Body    string
}

// Build implements mail.Mailable.
func (m Mail) Build(context.Context) mail.Message {
	return mail.Message{Subject: m.Subject, Text: m.Body}
}
