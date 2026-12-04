// Package notifications serves the Notifications page: a demo notification
// through each package channel and a demo email through the SendGrid mailer.
package notifications

import (
	"slices"
	"strings"

	"go.laravel.com/mail"
	"go.laravel.com/notification"
	"go.laravel.com/web"

	"github.com/ozkanozcan/ozsuite-go/laravelgo/sendgrid"

	"github.com/ozkanozcan/ozsuite-go-demo/integrations"
	"github.com/ozkanozcan/ozsuite-go-demo/notifications"
	"github.com/ozkanozcan/ozsuite-go-demo/ozsuite"
)

// channel is one row of the status table and one option of the select.
type channel struct {
	Name string
	Live bool
	// Recipient is what the form suggests: the notifiable's route for it.
	Recipient string
	// Env lists the variables that make the channel live.
	Env []string
}

type notifyForm struct {
	Channel   string `json:"channel"`
	Recipient string `json:"recipient"`
	Text      string `json:"text"`
}

type mailForm struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

type page struct {
	Notify   notifyForm
	Mail     mailForm
	Channels []channel
	// SendGrid is the status row of the mailer.
	SendGrid channel
	// NotifyRun and MailRun are the outcome of the form just submitted.
	NotifyRun, MailRun *integrations.Run
}

var recipients = map[string]string{
	"telegram":     "123456789",
	"whatsapp":     "+905320000000",
	"twilio":       "+15558675309",
	"netgsm":       "05320000000",
	"iletimerkezi": "05320000000",
	"mutlucell":    "05320000000",
}

var env = map[string][]string{
	"telegram":     {"TELEGRAM_BOT_TOKEN"},
	"whatsapp":     {"WHATSAPP_ACCESS_TOKEN", "WHATSAPP_PHONE_NUMBER_ID"},
	"twilio":       {"TWILIO_ACCOUNT_SID", "TWILIO_AUTH_TOKEN", "TWILIO_FROM"},
	"netgsm":       {"NETGSM_USERCODE", "NETGSM_PASSWORD", "NETGSM_HEADER"},
	"iletimerkezi": {"ILETIMERKEZI_KEY", "ILETIMERKEZI_HASH", "ILETIMERKEZI_SENDER"},
	"mutlucell":    {"MUTLUCELL_USERNAME", "MUTLUCELL_PASSWORD", "MUTLUCELL_ORIGINATOR"},
	"sendgrid":     {"SENDGRID_API_KEY"},
}

func newPage(r *web.Request, notify notifyForm, mailing mailForm) page {
	demo := ozsuite.DemoFrom(r)
	row := func(name string) channel {
		return channel{Name: name, Live: demo.Live(name), Recipient: recipients[name], Env: env[name]}
	}

	p := page{Notify: notify, Mail: mailing, SendGrid: row("sendgrid")}
	for _, name := range notifications.Channels {
		p.Channels = append(p.Channels, row(name))
	}

	return p
}

func defaults() (notifyForm, mailForm) {
	return notifyForm{
		Channel:   notifications.Channels[0],
		Recipient: recipients[notifications.Channels[0]],
		Text:      "Hello from the OzSuite demo",
	}, mailForm{
		To:      "taylor@example.com",
		Subject: "Hello from the OzSuite demo",
		Body:    "This email went through the SendGrid mail transport.",
	}
}

// Show renders both forms and the status table. It sends nothing.
func Show(r *web.Request) *web.Response {
	notify, mailing := defaults()

	return web.View("notifications", newPage(r, notify, mailing))
}

// Send delivers the demo notification through the chosen package channel.
func Send(r *web.Request) *web.Response {
	notify, mailing := defaults()
	in, err := r.Bind[notifyForm]()
	if err != nil {
		return web.Fail(err)
	}
	if res := ozsuite.TooLong(r, 500, map[string]string{"channel": in.Channel, "recipient": in.Recipient, "text": in.Text}); res != nil {
		return res
	}
	p := newPage(r, notify, mailing)
	if in.Channel == "" {
		in.Channel = notify.Channel
	}
	if in.Recipient == "" {
		in.Recipient = recipients[in.Channel]
	}
	if in.Text == "" {
		in.Text = notify.Text
	}
	p.Notify = in

	if !slices.Contains(notifications.Channels, in.Channel) {
		return web.Invalid("channel", "Choose one of the channels.")
	}
	p.NotifyRun = integrations.Do(r, in.Channel, func() ([]integrations.Fact, error) {
		to := notification.Routes{in.Channel: strings.TrimSpace(in.Recipient)}
		if err := notification.Send(r, notifications.Demo{Channel: in.Channel, Text: in.Text}, to); err != nil {
			return nil, err
		}

		return []integrations.Fact{
			{Label: "Channel", Value: in.Channel},
			{Label: "Recipient", Value: in.Recipient},
			{Label: "Notification", Value: "sent through notification.Send"},
		}, nil
	})

	return web.View("notifications", p)
}

// Mail sends the demo email through the SendGrid mailer.
func Mail(r *web.Request) *web.Response {
	notify, mailing := defaults()
	in, err := r.Bind[mailForm]()
	if err != nil {
		return web.Fail(err)
	}
	if res := ozsuite.TooLong(r, 2000, map[string]string{"to": in.To, "subject": in.Subject, "body": in.Body}); res != nil {
		return res
	}
	p := newPage(r, notify, mailing)
	if in.To == "" {
		in.To = mailing.To
	}
	if in.Subject == "" {
		in.Subject = mailing.Subject
	}
	if in.Body == "" {
		in.Body = mailing.Body
	}
	p.Mail = in

	p.MailRun = integrations.Do(r, "sendgrid", func() ([]integrations.Fact, error) {
		err := mail.Use(sendgrid.MailerName).To(mail.Address{Email: in.To}).Send(r, notifications.Mail{Subject: in.Subject, Body: in.Body})
		if err != nil {
			return nil, err
		}

		return []integrations.Fact{
			{Label: "Mailer", Value: sendgrid.MailerName},
			{Label: "To", Value: in.To},
			{Label: "Subject", Value: in.Subject},
		}, nil
	})

	return web.View("notifications", p)
}
