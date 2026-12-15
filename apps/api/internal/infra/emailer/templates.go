package emailer

import (
	"embed"
	"errors"
	"html/template"
)

//go:embed templates/*.html
var templateFiles embed.FS

var errUnknownTemplate = errors.New("unknown email template")

const emailVerificationTemplate = "email_verification"

var templates = map[string]emailTemplate{
	emailVerificationTemplate: mustParseTemplate("Verify your email address | Mellow", "email_verification.html"),
}

type emailTemplate struct {
	Subject string
	HTML    *template.Template
}

func mustParseTemplate(subject, file string) emailTemplate {
	return emailTemplate{
		Subject: subject,
		HTML:    template.Must(template.ParseFS(templateFiles, "templates/"+file)),
	}
}
