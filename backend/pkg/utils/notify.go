package utils

import (
	"Blog-backend/global"
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"net/smtp"
	"strings"
	"time"
)

// NotifyConfigured returns true if either SMTP or Webhook is configured in config.yaml.
func NotifyConfigured() bool {
	if global.Config == nil {
		return false
	}
	webhook := strings.TrimSpace(global.Config.GetString("notify.webhook_url"))
	smtpHost := strings.TrimSpace(global.Config.GetString("notify.smtp_host"))
	smtpUser := strings.TrimSpace(global.Config.GetString("notify.smtp_user"))
	smtpPass := strings.TrimSpace(global.Config.GetString("notify.smtp_pass"))
	return webhook != "" || (smtpHost != "" && smtpUser != "" && smtpPass != "")
}

// SendNotificationAsync dispatches a notification in the background without blocking HTTP responses.
func SendNotificationAsync(subject, body string) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("[notify] panic recovered: %v", r)
			}
		}()
		if err := SendNotification(subject, body); err != nil {
			log.Printf("[notify] send failed (%s): %v", subject, err)
		}
	}()
}

// SendNotification sends an alert/notice via configured Webhook and/or SMTP channels.
func SendNotification(subject, body string) error {
	if global.Config == nil {
		return nil
	}

	webhookURL := strings.TrimSpace(global.Config.GetString("notify.webhook_url"))
	smtpHost := strings.TrimSpace(global.Config.GetString("notify.smtp_host"))
	smtpPort := global.Config.GetInt("notify.smtp_port")
	smtpUser := strings.TrimSpace(global.Config.GetString("notify.smtp_user"))
	smtpPass := strings.TrimSpace(global.Config.GetString("notify.smtp_pass"))
	fromEmail := strings.TrimSpace(global.Config.GetString("notify.from_email"))
	toEmail := strings.TrimSpace(global.Config.GetString("notify.to_email"))

	if toEmail == "" {
		toEmail = smtpUser
	}
	if fromEmail == "" {
		fromEmail = smtpUser
	}
	if smtpPort <= 0 {
		smtpPort = 465
	}

	sentAny := false
	var errs []string

	if webhookURL != "" {
		sentAny = true
		if err := sendWebhook(webhookURL, subject, body); err != nil {
			errs = append(errs, "webhook: "+err.Error())
		}
	}

	if smtpHost != "" && smtpUser != "" && smtpPass != "" && toEmail != "" {
		sentAny = true
		if err := sendSMTPMail(smtpHost, smtpPort, smtpUser, smtpPass, fromEmail, toEmail, subject, body); err != nil {
			errs = append(errs, "smtp: "+err.Error())
		}
	}

	if !sentAny {
		log.Printf("[notify] 未配置 notify.smtp_* 或 notify.webhook_url，跳过推送：%s", subject)
		return nil
	}

	if len(errs) > 0 {
		return fmt.Errorf(strings.Join(errs, "; "))
	}
	return nil
}

func sendWebhook(webhookURL, subject, body string) error {
	text := fmt.Sprintf("【%s】\n%s", subject, body)

	var payload any
	lower := strings.ToLower(webhookURL)
	switch {
	case strings.Contains(lower, "oapi.dingtalk.com"), strings.Contains(lower, "qyapi.weixin.qq.com"):
		payload = map[string]any{
			"msgtype": "text",
			"text": map[string]string{
				"content": text,
			},
		}
	default:
		// Feishu / Lark / generic webhook
		payload = map[string]any{
			"msg_type": "text",
			"content": map[string]string{
				"text": text,
			},
		}
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post(webhookURL, "application/json", bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	return nil
}

func sendSMTPMail(host string, port int, user, pass, from, to, subject, body string) error {
	encodedSubject := mime.BEncoding.Encode("UTF-8", subject)
	msg := strings.Builder{}
	msg.WriteString(fmt.Sprintf("From: BigSmartie Blog <%s>\r\n", from))
	msg.WriteString(fmt.Sprintf("To: <%s>\r\n", to))
	msg.WriteString(fmt.Sprintf("Subject: %s\r\n", encodedSubject))
	msg.WriteString("MIME-Version: 1.0\r\n")
	msg.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	msg.WriteString("\r\n")
	msg.WriteString(body)

	addr := fmt.Sprintf("%s:%d", host, port)
	auth := smtp.PlainAuth("", user, pass, host)

	if port == 465 {
		dialer := &net.Dialer{Timeout: 10 * time.Second}
		conn, err := tls.DialWithDialer(dialer, "tcp", addr, &tls.Config{
			ServerName: host,
			MinVersion: tls.VersionTLS12,
		})
		if err != nil {
			return err
		}
		defer conn.Close()

		client, err := smtp.NewClient(conn, host)
		if err != nil {
			return err
		}
		defer client.Close()

		if err := client.Auth(auth); err != nil {
			return err
		}
		if err := client.Mail(from); err != nil {
			return err
		}
		if err := client.Rcpt(to); err != nil {
			return err
		}
		w, err := client.Data()
		if err != nil {
			return err
		}
		if _, err := w.Write([]byte(msg.String())); err != nil {
			_ = w.Close()
			return err
		}
		if err := w.Close(); err != nil {
			return err
		}
		return client.Quit()
	}

	return smtp.SendMail(addr, auth, from, []string{to}, []byte(msg.String()))
}
