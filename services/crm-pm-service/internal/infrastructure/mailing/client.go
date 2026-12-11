package mailing

import (
	"context"
	"net/http"
	"time"

	"github.com/resend/resend-go/v4"
)

const sendTimeout = 10 * time.Second

type client struct {
	resend *resend.Client
}

func newClient(apiKey string) *client {
	return &client{
		resend: resend.NewCustomClient(&http.Client{
			Timeout: sendTimeout,
		},
			apiKey),
	}
}

func (c *client) send(ctx context.Context, data mailData) error {
	attachments := make([]*resend.Attachment, len(data.attachments))
	for i, a := range data.attachments {
		attachments[i] = &resend.Attachment{
			Filename: a.filename,
			Content:  a.content,
		}
	}

	params := &resend.SendEmailRequest{
		To:      []string{data.to},
		ReplyTo: data.replyTo,
		Subject: data.subject,
		Template: &resend.EmailTemplate{
			Id:        data.templateID,
			Variables: data.variables,
		},
		Attachments: attachments,
	}

	opts := &resend.SendEmailOptions{
		IdempotencyKey: data.idempotencyKey,
	}

	if _, err := c.resend.Emails.SendWithOptions(ctx, params, opts); err != nil {
		return translateError(err)
	}

	return nil
}
