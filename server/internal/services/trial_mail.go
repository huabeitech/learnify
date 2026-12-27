package services

import (
	"crypto/tls"
	"fmt"
	"learnify/server/internal/config"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"net/url"
	"strings"
	"time"
)

func SendActivation(recipient, token string) error {
	cfg := config.Current()
	s := cfg.SMTP
	base, e := url.Parse(cfg.PublicWebURL)
	sender, err := mail.ParseAddress(s.Username)
	if e != nil || base.Host == "" || base.Scheme != "https" && base.Scheme != "http" ||
		err != nil ||
		sender.Address != s.Username {
		return fmt.Errorf("请检查邮件及访问地址配置")
	}
	link := strings.TrimSuffix(cfg.PublicWebURL, "/") + "/activate#" + token
	conn, e := net.DialTimeout("tcp", net.JoinHostPort(s.Host, fmt.Sprint(s.Port)), 8*time.Second)
	if e != nil {
		return e
	}
	defer conn.Close()
	if e = conn.SetDeadline(time.Now().Add(15 * time.Second)); e != nil {
		return e
	}
	tlsCfg := &tls.Config{ServerName: s.Host, MinVersion: tls.VersionTLS12}
	if s.Port == 465 {
		conn = tls.Client(conn, tlsCfg)
	}
	client, e := smtp.NewClient(conn, s.Host)
	if e != nil {
		return e
	}
	defer client.Close()
	if s.Port != 465 {
		if e = client.StartTLS(tlsCfg); e != nil {
			return e
		}
	}
	if e = client.Auth(smtp.PlainAuth("", s.Username, s.Password, s.Host)); e != nil {
		return e
	}
	if e = client.Mail(s.Username); e != nil {
		return e
	}
	if e = client.Rcpt(recipient); e != nil {
		return e
	}
	body, e := client.Data()
	if e != nil {
		return e
	}
	_, e = fmt.Fprintf(
		body,
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n您的青禾学院试用账号已开通。请在 72 小时内打开下方链接设置密码，之后使用本邮箱登录。\r\n\r\n%s\r\n\r\n如非本人申请，请忽略此邮件。\r\n",
		sender.String(),
		recipient,
		mime.QEncoding.Encode("UTF-8", "青禾学院试用账号激活"),
		link,
	)
	if e != nil {
		return e
	}
	return body.Close()
}
