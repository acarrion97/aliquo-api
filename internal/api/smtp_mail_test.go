package api

import (
	"bufio"
	"context"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestParseSMTPConfig(t *testing.T) {
	t.Run("defaults security based on port", func(t *testing.T) {
		cfg, err := parseSMTPConfig(channelCredentials{
			"smtp_host": "smtp.example.com",
			"smtp_port": "587",
			"remitente": "ALIQUO <avisos@example.com>",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.Security != smtpSecurityStartTLS {
			t.Fatalf("expected starttls default for port 587, got %q", cfg.Security)
		}

		cfg465, err := parseSMTPConfig(channelCredentials{
			"smtp_host": "smtp.example.com",
			"smtp_port": "465",
			"remitente": "avisos@example.com",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg465.Security != smtpSecurityTLS {
			t.Fatalf("expected tls default for port 465, got %q", cfg465.Security)
		}
	})

	t.Run("rejects invalid host, port, sender, and security", func(t *testing.T) {
		cases := []struct {
			name string
			cred channelCredentials
		}{
			{"missing host", channelCredentials{"smtp_port": "587", "remitente": "a@b.com"}},
			{"scheme in host", channelCredentials{"smtp_host": "https://smtp.example.com", "smtp_port": "587", "remitente": "a@b.com"}},
			{"crlf in host", channelCredentials{"smtp_host": "smtp.example.com\r\nBcc: x@y.com", "smtp_port": "587", "remitente": "a@b.com"}},
			{"bad port", channelCredentials{"smtp_host": "smtp.example.com", "smtp_port": "70000", "remitente": "a@b.com"}},
			{"bad sender", channelCredentials{"smtp_host": "smtp.example.com", "smtp_port": "587", "remitente": "not-an-email"}},
			{"bad security", channelCredentials{"smtp_host": "smtp.example.com", "smtp_port": "587", "remitente": "a@b.com", "smtp_security": "ssl2"}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := parseSMTPConfig(tc.cred); err == nil {
					t.Fatalf("expected error for %s", tc.name)
				}
			})
		}
	})
}

func TestMergeEmailCredentialsPreservesPassword(t *testing.T) {
	prev := channelCredentials{
		"smtp_host":     "smtp.old.com",
		"smtp_port":     "587",
		"smtp_user":     "old@example.com",
		"smtp_password": "secret-password",
		"smtp_security": "starttls",
		"remitente":     "avisos@example.com",
	}
	merged, err := mergeEmailCredentials(prev, channelCredentials{
		"smtp_host":     "smtp.new.com",
		"smtp_password": "",
	})
	if err != nil {
		t.Fatalf("mergeEmailCredentials failed: %v", err)
	}
	if merged["smtp_host"] != "smtp.new.com" || merged["smtp_password"] != "secret-password" {
		t.Fatalf("unexpected merged credentials: %#v", merged)
	}

	resp := buildEmailChannelResponse(true, merged, nil)
	if resp["conectado"] != true || resp["password_configurado"] != true || resp["smtp_host"] != "smtp.new.com" {
		t.Fatalf("unexpected email response: %#v", resp)
	}
	if _, leaked := resp["smtp_password"]; leaked {
		t.Fatalf("email response leaked smtp_password")
	}
}

func TestBuildEmailChannelResponseLegacyResendRequiresSMTP(t *testing.T) {
	legacy := channelCredentials{
		"api_key":   "re_12345",
		"remitente": "avisos@example.com",
	}
	resp := buildEmailChannelResponse(true, legacy, nil)
	if resp["configurado"] != true || resp["conectado"] != false {
		t.Fatalf("expected legacy Resend row to report configurado=true, conectado=false; got %#v", resp)
	}
}

func startMockSMTPServer(t *testing.T, advertiseSTARTTLS bool) (host string, port string, received chan string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen mock smtp: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	host, port, _ = net.SplitHostPort(ln.Addr().String())
	received = make(chan string, 1)

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		r := bufio.NewReader(conn)
		write := func(s string) { _, _ = conn.Write([]byte(s + "\r\n")) }
		write("220 mock.local ESMTP ready")
		var msg strings.Builder
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			line = strings.TrimRight(line, "\r\n")
			upper := strings.ToUpper(line)
			switch {
			case strings.HasPrefix(upper, "EHLO") || strings.HasPrefix(upper, "HELO"):
				write("250-mock.local")
				if advertiseSTARTTLS {
					write("250-STARTTLS")
				}
				write("250 AUTH PLAIN")
			case strings.HasPrefix(upper, "AUTH PLAIN"):
				write("235 2.7.0 Authentication successful")
			case strings.HasPrefix(upper, "MAIL FROM:"):
				write("250 2.1.0 Ok")
			case strings.HasPrefix(upper, "RCPT TO:"):
				write("250 2.1.5 Ok")
			case upper == "DATA":
				write("354 End data with <CR><LF>.<CR><LF>")
				for {
					dataLine, err := r.ReadString('\n')
					if err != nil {
						return
					}
					if strings.TrimRight(dataLine, "\r\n") == "." {
						break
					}
					msg.WriteString(dataLine)
				}
				write("250 2.0.0 Ok: queued")
			case upper == "QUIT":
				write("221 2.0.0 Bye")
				received <- msg.String()
				return
			default:
				write("250 Ok")
			}
		}
	}()
	return host, port, received
}

func TestSendSMTPTestEmailEndToEnd(t *testing.T) {
	t.Run("plain relay with auth on localhost", func(t *testing.T) {
		host, port, received := startMockSMTPServer(t, false)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		msgID, err := sendSMTPTestEmail(ctx, channelCredentials{
			"smtp_host":     host,
			"smtp_port":     port,
			"smtp_security": smtpSecurityNone,
			"smtp_user":     "admin@example.com",
			"smtp_password": "secret",
			"remitente":     "ALIQUO <avisos@example.com>",
		}, "destino@example.com")
		if err != nil {
			t.Fatalf("sendSMTPTestEmail failed: %v", err)
		}
		if !strings.HasPrefix(msgID, "<") || !strings.HasSuffix(msgID, "@example.com>") {
			t.Fatalf("unexpected Message-ID: %q", msgID)
		}
		select {
		case raw := <-received:
			if !strings.Contains(raw, "Message-ID: "+msgID) || !strings.Contains(raw, "To: <destino@example.com>") {
				t.Fatalf("unexpected message headers:\n%s", raw)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("timed out waiting for mock SMTP server")
		}
	})

	t.Run("starttls fails when server lacks capability", func(t *testing.T) {
		host, port, _ := startMockSMTPServer(t, false)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if _, err := sendSMTPTestEmail(ctx, channelCredentials{
			"smtp_host":     host,
			"smtp_port":     port,
			"smtp_security": smtpSecurityStartTLS,
			"remitente":     "avisos@example.com",
		}, "destino@example.com"); err == nil {
			t.Fatal("expected error when server does not support STARTTLS")
		}
	})

	t.Run("rejects CRLF injection in recipient", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if _, err := sendSMTPTestEmail(ctx, channelCredentials{
			"smtp_host":     "127.0.0.1",
			"smtp_port":     strconv.Itoa(2525),
			"smtp_security": smtpSecurityNone,
			"remitente":     "avisos@example.com",
		}, "victim@example.com\r\nBcc: attacker@evil.com"); err == nil {
			t.Fatal("expected error for CRLF in recipient")
		}
	})
}
