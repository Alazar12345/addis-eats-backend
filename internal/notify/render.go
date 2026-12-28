package notify

import (
	"bytes"
	"embed"
	"fmt"
	htmltmpl "html/template"
	texttmpl "text/template"
)

//go:embed templates/*.tmpl
var templateFS embed.FS

type Renderer struct {
	text *texttmpl.Template
	html *htmltmpl.Template
}

func NewRenderer() (*Renderer, error) {
	t, err := texttmpl.ParseFS(templateFS, "templates/*.tmpl")
	if err != nil {
		return nil, fmt.Errorf("parse text templates: %w", err)
	}
	h, err := htmltmpl.ParseFS(templateFS, "templates/*.tmpl")
	if err != nil {
		return nil, fmt.Errorf("parse html templates: %w", err)
	}
	return &Renderer{text: t, html: h}, nil
}

type Rendered struct {
	Subject string
	Plain   string
	HTML    string
}

func (r *Renderer) Render(n Notification) (Rendered, error) {
	var subj, plain, html bytes.Buffer
	if err := r.text.ExecuteTemplate(&subj, "subject", n.Data); err != nil {
		return Rendered{}, err
	}
	if err := r.text.ExecuteTemplate(&plain, "plain", n.Data); err != nil {
		return Rendered{}, err
	}
	if err := r.html.ExecuteTemplate(&html, "html", n.Data); err != nil {
		return Rendered{}, err
	}
	return Rendered{
		Subject: subj.String(),
		Plain:   plain.String(),
		HTML:    html.String(),
	}, nil
}

func BuildMultipart(from, to string, msg Rendered, boundary string) string {
	var b bytes.Buffer
	fmt.Fprintf(&b, "From: %s\r\n", from)
	fmt.Fprintf(&b, "To: %s\r\n", to)
	fmt.Fprintf(&b, "Subject: %s\r\n", msg.Subject)
	fmt.Fprintf(&b, "MIME-Version: 1.0\r\n")
	fmt.Fprintf(&b, "Content-Type: multipart/alternative; boundary=%s\r\n\r\n", boundary)

	fmt.Fprintf(&b, "--%s\r\n", boundary)
	fmt.Fprintf(&b, "Content-Type: text/plain; charset=UTF-8\r\n\r\n")
	b.WriteString(msg.Plain)
	b.WriteString("\r\n")

	fmt.Fprintf(&b, "--%s\r\n", boundary)
	fmt.Fprintf(&b, "Content-Type: text/html; charset=UTF-8\r\n\r\n")
	b.WriteString(msg.HTML)
	b.WriteString("\r\n")

	fmt.Fprintf(&b, "--%s--\r\n", boundary)
	return b.String()
}
