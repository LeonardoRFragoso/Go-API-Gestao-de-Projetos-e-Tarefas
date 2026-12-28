package mailer

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// Mailer sends transactional email.
type Mailer interface {
	SendPasswordResetEmail(to string, resetLink string) error
}

// ResendMailer sends email through the Resend API (https://resend.com).
type ResendMailer struct {
	apiKey string
	from   string
	client *http.Client
}

func NewResendMailer(apiKey, from string) *ResendMailer {
	return &ResendMailer{
		apiKey: apiKey,
		from:   from,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

type resendRequest struct {
	From    string   `json:"from"`
	To      []string `json:"to"`
	Subject string   `json:"subject"`
	HTML    string   `json:"html"`
	Text    string   `json:"text"`
}

func (m *ResendMailer) SendPasswordResetEmail(to string, resetLink string) error {
	subject := "Redefinição de senha — TaskFlow"
	text := "Olá,\n\nRecebemos um pedido para redefinir a senha da sua conta no TaskFlow.\n" +
		"Use o link abaixo para criar uma nova senha (válido por 1 hora e de uso único):\n\n" +
		resetLink + "\n\nSe você não fez este pedido, ignore este e-mail: sua senha permanece a mesma.\n\nEquipe Codeiro"
	html := "<p>Olá,</p>" +
		"<p>Recebemos um pedido para redefinir a senha da sua conta no <strong>TaskFlow</strong>.</p>" +
		"<p><a href=\"" + resetLink + "\">Clique aqui para criar uma nova senha</a> " +
		"(link válido por 1 hora e de uso único).</p>" +
		"<p>Se você não fez este pedido, ignore este e-mail: sua senha permanece a mesma.</p>" +
		"<p>Equipe Codeiro</p>"

	payload, err := json.Marshal(resendRequest{
		From:    m.from,
		To:      []string{to},
		Subject: subject,
		HTML:    html,
		Text:    text,
	})
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+m.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := m.client.Do(req)
	if err != nil {
		return fmt.Errorf("resend request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("resend returned status %d", resp.StatusCode)
	}

	return nil
}

// LogMailer is a fallback used when no email provider is configured:
// the reset link is written to the server log instead of being sent.
// It exists so local/dev environments can complete the flow end to end.
type LogMailer struct{}

func (m *LogMailer) SendPasswordResetEmail(to string, resetLink string) error {
	log.Printf("[mailer] email disabled (RESEND_API_KEY not set) — password reset link for %s: %s", to, resetLink)
	return nil
}
