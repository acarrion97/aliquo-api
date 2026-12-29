package api

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

const (
	emailChannel           = "correo"
	smtpSecurityStartTLS   = "starttls"
	smtpSecurityTLS        = "tls"
	smtpSecurityNone       = "none"
	smtpTestEmailSubject   = "Prueba de notificaciones ALIQUO"
	smtpTestEmailBodyText  = "La conexión de correo de esta comunidad está funcionando correctamente."
	smtpDefaultDialTimeout = 10 * time.Second
)

type smtpConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Security string
	From     *mail.Address
}

func defaultSMTPSecurityForPort(port int) string {
	if port == 465 {
		return smtpSecurityTLS
	}
	return smtpSecurityStartTLS
}

func parseSMTPConfig(credentials channelCredentials) (*smtpConfig, error) {
	host := strings.TrimSpace(credentials["smtp_host"])
	if host == "" {
		return nil, errors.New("smtp_host is required")
	}
	if strings.ContainsAny(host, " \t\r\n\x00/") || strings.Contains(host, "://") {
		return nil, errors.New("invalid smtp_host")
	}

	portStr := strings.TrimSpace(credentials["smtp_port"])
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return nil, errors.New("smtp_port must be a valid port between 1 and 65535")
	}

	fromRaw := strings.TrimSpace(credentials["remitente"])
	if fromRaw == "" || strings.ContainsAny(fromRaw, "\r\n\x00") {
		return nil, errors.New("remitente is required")
	}
	fromAddr, err := mail.ParseAddress(fromRaw)
	if err != nil {
		return nil, errors.New("remitente must be a valid email address")
	}

	security := strings.ToLower(strings.TrimSpace(credentials["smtp_security"]))
	if security == "" {
		security = defaultSMTPSecurityForPort(port)
	}
	switch security {
	case smtpSecurityStartTLS, smtpSecurityTLS, smtpSecurityNone:
	default:
		return nil, errors.New("smtp_security must be 'starttls', 'tls', or 'none'")
	}

	user := strings.TrimSpace(credentials["smtp_user"])
	if strings.ContainsAny(user, "\r\n\x00") {
		return nil, errors.New("invalid smtp_user")
	}
	password := credentials["smtp_password"]
	if strings.ContainsAny(password, "\r\n\x00") {
		return nil, errors.New("invalid smtp_password")
	}

	return &smtpConfig{
		Host:     host,
		Port:     port,
		User:     user,
		Password: password,
		Security: security,
		From:     fromAddr,
	}, nil
}

func mergeEmailCredentials(previous, incoming channelCredentials) (channelCredentials, error) {
	merged := channelCredentials{}
	for k, v := range previous {
		if containsString(channelFields[emailChannel], k) {
			merged[k] = v
		}
	}

	for _, key := range []string{"smtp_host", "smtp_port", "remitente"} {
		if val, provided := incoming[key]; provided && strings.TrimSpace(val) != "" {
			merged[key] = strings.TrimSpace(val)
		}
	}
	if val, provided := incoming["smtp_user"]; provided {
		merged["smtp_user"] = strings.TrimSpace(val)
		if merged["smtp_user"] == "" {
			delete(merged, "smtp_user")
		}
	}
	if val, provided := incoming["smtp_security"]; provided {
		sec := strings.ToLower(strings.TrimSpace(val))
		if sec != "" {
			merged["smtp_security"] = sec
		}
	}
	if val, provided := incoming["smtp_password"]; provided && val != "" {
		merged["smtp_password"] = val
	}

	cfg, err := parseSMTPConfig(merged)
	if err != nil {
		return nil, err
	}
	merged["smtp_security"] = cfg.Security
	return merged, nil
}

func buildEmailChannelResponse(configured bool, credentials channelCredentials, updated *time.Time) map[string]any {
	_, err := parseSMTPConfig(credentials)
	hasSMTP := configured && err == nil

	data := map[string]any{
		"configurado": configured,
		"conectado":   hasSMTP,
		"campos":      channelFields[emailChannel],
	}
	if hasSMTP {
		data["smtp_host"] = credentials["smtp_host"]
		data["smtp_port"] = credentials["smtp_port"]
		data["smtp_user"] = credentials["smtp_user"]
		data["smtp_security"] = credentials["smtp_security"]
		if data["smtp_security"] == "" {
			port, _ := strconv.Atoi(credentials["smtp_port"])
			data["smtp_security"] = defaultSMTPSecurityForPort(port)
		}
		data["remitente"] = credentials["remitente"]
		data["password_configurado"] = credentials["smtp_password"] != ""
	}
	if updated != nil {
		data["fecha_modificacion"] = *updated
	}
	return data
}

func sendSMTPTestEmail(ctx context.Context, credentials channelCredentials, recipientRaw string) (string, error) {
	cfg, err := parseSMTPConfig(credentials)
	if err != nil {
		return "", err
	}
	recipientRaw = strings.TrimSpace(recipientRaw)
	if recipientRaw == "" || strings.ContainsAny(recipientRaw, "\r\n\x00") {
		return "", errors.New("invalid recipient email address")
	}
	toAddr, err := mail.ParseAddress(recipientRaw)
	if err != nil {
		return "", errors.New("invalid recipient email address")
	}

	messageID := buildSMTPMessageID(cfg.From.Address)
	msg := buildSMTPMessage(cfg.From, toAddr, smtpTestEmailSubject, smtpTestEmailBodyText, messageID, time.Now())

	addr := net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	dialer := &net.Dialer{Timeout: smtpDefaultDialTimeout}
	tlsCfg := &tls.Config{
		ServerName: cfg.Host,
		MinVersion: tls.VersionTLS12,
	}

	var conn net.Conn
	if cfg.Security == smtpSecurityTLS {
		tlsDialer := &tls.Dialer{NetDialer: dialer, Config: tlsCfg}
		conn, err = tlsDialer.DialContext(ctx, "tcp", addr)
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return "", fmt.Errorf("smtp dial failed: %w", err)
	}
	defer conn.Close()

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}

	client, err := smtp.NewClient(conn, cfg.Host)
	if err != nil {
		return "", fmt.Errorf("smtp handshake failed: %w", err)
	}
	defer func() {
		_ = client.Close()
	}()

	if cfg.Security == smtpSecurityStartTLS {
		ok, _ := client.Extension("STARTTLS")
		if !ok {
			return "", errors.New("smtp server does not support STARTTLS")
		}
		if err := client.StartTLS(tlsCfg); err != nil {
			return "", fmt.Errorf("smtp STARTTLS failed: %w", err)
		}
	}

	if cfg.User != "" || cfg.Password != "" {
		ok, authMechs := client.Extension("AUTH")
		if !ok {
			return "", errors.New("smtp server does not advertise AUTH")
		}
		auth := selectSMTPAuth(authMechs, cfg.Host, cfg.User, cfg.Password)
		if err := client.Auth(auth); err != nil {
			return "", fmt.Errorf("smtp auth failed: %w", err)
		}
	}

	if err := client.Mail(cfg.From.Address); err != nil {
		return "", fmt.Errorf("smtp MAIL FROM failed: %w", err)
	}
	if err := client.Rcpt(toAddr.Address); err != nil {
		return "", fmt.Errorf("smtp RCPT TO failed: %w", err)
	}
	wc, err := client.Data()
	if err != nil {
		return "", fmt.Errorf("smtp DATA failed: %w", err)
	}
	if _, err := wc.Write(msg); err != nil {
		_ = wc.Close()
		return "", fmt.Errorf("smtp write failed: %w", err)
	}
	if err := wc.Close(); err != nil {
		return "", fmt.Errorf("smtp commit failed: %w", err)
	}
	_ = client.Quit()
	return messageID, nil
}

func selectSMTPAuth(mechanisms, host, user, password string) smtp.Auth {
	upper := strings.ToUpper(mechanisms)
	if strings.Contains(upper, "PLAIN") || !strings.Contains(upper, "LOGIN") {
		return smtp.PlainAuth("", user, password, host)
	}
	return &smtpLoginAuth{username: user, password: password}
}

type smtpLoginAuth struct {
	username string
	password string
}

func (a *smtpLoginAuth) Start(server *smtp.ServerInfo) (string, []byte, error) {
	if !server.TLS && !isLocalSMTPHost(server.Name) {
		return "", nil, errors.New("unencrypted connection")
	}
	return "LOGIN", nil, nil
}

func (a *smtpLoginAuth) Next(fromServer []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	prompt := strings.ToLower(strings.TrimSpace(string(fromServer)))
	switch {
	case strings.Contains(prompt, "username") || strings.Contains(prompt, "user"):
		return []byte(a.username), nil
	case strings.Contains(prompt, "password") || strings.Contains(prompt, "pass"):
		return []byte(a.password), nil
	default:
		return nil, errors.New("unexpected SMTP LOGIN prompt")
	}
}

func isLocalSMTPHost(name string) bool {
	return name == "localhost" || name == "127.0.0.1" || name == "::1"
}

func buildSMTPMessageID(fromEmail string) string {
	domain := "aliquo.local"
	if at := strings.LastIndex(fromEmail, "@"); at >= 0 && at+1 < len(fromEmail) {
		domain = strings.TrimSpace(fromEmail[at+1:])
	}
	raw := make([]byte, 12)
	if _, err := rand.Read(raw); err != nil {
		return fmt.Sprintf("<%d@%s>", time.Now().UnixNano(), domain)
	}
	return fmt.Sprintf("<%s@%s>", hex.EncodeToString(raw), domain)
}

func buildSMTPMessage(from, to *mail.Address, subject, body, messageID string, now time.Time) []byte {
	var b strings.Builder
	b.WriteString("From: " + from.String() + "\r\n")
	b.WriteString("To: " + to.String() + "\r\n")
	b.WriteString("Subject: " + mime.QEncoding.Encode("UTF-8", subject) + "\r\n")
	b.WriteString("Date: " + now.Format(time.RFC1123Z) + "\r\n")
	b.WriteString("Message-ID: " + messageID + "\r\n")
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	b.WriteString("Content-Transfer-Encoding: 8bit\r\n")
	b.WriteString("\r\n")
	normalized := strings.ReplaceAll(body, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\n", "\r\n")
	b.WriteString(normalized + "\r\n")
	return []byte(b.String())
}
