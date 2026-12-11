package mailing

import (
	"context"
	"fmt"
	"html"

	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/mailmod"
)

// TODO: el idioma debe venir del quote o perfil del freelancer
const defaultLang = "es"

// * Un template y un subject por idioma
var quoteTemplates = map[string]string{
	"es": "quote-send-es",
	"en": "quote-send-en",
}
var quoteSubjects = map[string]string{
	"es": "%s te envió una cotización: %s",
	"en": "%s sent you a quote: %s",
}

var monthsES = [...]string{
	"Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio",
	"Julio", "Agosto", "Septiembre", "Octubre", "Noviembre", "Diciembre",
}

type QuoteMailer struct {
	client *client
}

func NewQuoteMailer(apiKey string) *QuoteMailer {
	return &QuoteMailer{
		client: newClient(apiKey),
	}
}

func (m *QuoteMailer) SendQuote(ctx context.Context, qe mailmod.QuoteEmailData) error {
	if err := m.client.send(ctx, buildQuoteMsg(qe)); err != nil {
		return fmt.Errorf("mailing: send quote: %s: %w", qe.QuoteNumber, err)
	}

	return nil
}

// * Separado de SendQuote para probar el armado de variables sin red
func buildQuoteMsg(qe mailmod.QuoteEmailData) mailData {
	lang := qe.Lang
	templateID, ok := quoteTemplates[lang]
	if !ok {
		lang, templateID = defaultLang, quoteTemplates[defaultLang]
	}

	senderName := singleLine(qe.SenderName)
	projectTitle := singleLine(qe.ProjectTitle)

	return mailData{
		to:         qe.To,
		replyTo:    qe.ReplyTo,
		subject:    fmt.Sprintf(quoteSubjects[lang], senderName, projectTitle),
		templateID: templateID,
		// ! Resend NO escapa las variables: las inserta tal cual en el HTML (verificado con "Mostrar original")
		// ! Todo texto escrito por el usuario pasa por html.EscapeString antes de llegar aqui
		// ! Las llaves deben coincidir con las variables del template
		variables: map[string]any{
			"CLIENT_NAME":   htmlText(qe.ClientName),
			"SENDER_NAME":   htmlText(qe.SenderName),
			"PROJECT_TITLE": htmlText(qe.ProjectTitle),
			"QUOTE_NUMBER":  qe.QuoteNumber,
			"TOTAL":         qe.Total.Format(qe.Currency),
			"VALID_UNTIL":   formatDate(qe.ValidUntil, lang),
			"PUBLIC_URL":    html.EscapeString(qe.PublicURL),
		},
		attachments: []attachment{
			{
				filename: qe.QuoteNumber + ".pdf",
				content:  qe.PDF,
			},
		},
		idempotencyKey: qe.IdempotencyKey,
	}
}
