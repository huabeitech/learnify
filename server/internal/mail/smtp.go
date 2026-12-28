package mail

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"net/url"
	"strconv"
	"strings"
	"time"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/httpx"
)

func encryption(cfg config.Config) (cipher.AEAD, error) {
	k, err := base64.StdEncoding.DecodeString(cfg.MailEncryptionKey)
	if err != nil || len(k) != 32 {
		return nil, errors.New("请配置有效的邮件加密密钥")
	}
	block, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}
func Validate(cfg config.Config) error {
	s := cfg.SMTP
	invalid := func(msg string) error { return httpx.NewError(httpx.CodeInvalidParam, msg) }
	if s.Host == "" || s.Password == "" || s.Username == "" || s.Port < 1 || s.Port > 65535 {
		return invalid("SMTP 邮件服务未配置完整，请联系系统管理员或改用初始密码")
	}
	from, e := mail.ParseAddress(s.From)
	if e != nil || from.Address != s.From || strings.ContainsAny(s.FromName, "\r\n") {
		return invalid("SMTP 发件人配置无效")
	}
	u, e := url.Parse(cfg.PublicWebURL)
	if e != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" ||
		u.Path != "" && u.Path != "/" ||
		(u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1") && cfg.AppEnv == "development")) {
		return invalid("请配置有效的系统访问地址 PUBLIC_WEB_URL")
	}
	if _, e = encryption(cfg); e != nil {
		return invalid(e.Error())
	}
	return nil
}

func Seal(cfg config.Config, r *model.MailRecord, token string) error {
	a, e := encryption(cfg)
	if e != nil {
		return e
	}
	link := strings.TrimRight(cfg.PublicWebURL, "/") + "/activate#token=" + token
	r.PayloadEncrypted = base64.StdEncoding.EncodeToString(
		a.Seal(nil, nil, []byte(link), []byte(r.MessageID+r.Recipient)),
	)
	return nil
}

func message(cfg config.Config, r *model.MailRecord) ([]byte, error) {
	a, e := encryption(cfg)
	if e != nil {
		return nil, e
	}
	data, e := base64.StdEncoding.DecodeString(r.PayloadEncrypted)
	if e != nil {
		return nil, e
	}
	link, e := a.Open(nil, nil, data, []byte(r.MessageID+r.Recipient))
	if e != nil {
		return nil, e
	}
	var content Content
	if e = json.Unmarshal([]byte(r.Content), &content); e != nil {
		return nil, e
	}
	html, plain, e := Render(content, string(link))
	if e != nil {
		return nil, e
	}
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	from := mail.Address{Name: r.SenderName, Address: r.Sender}
	to := mail.Address{Address: r.Recipient}
	fmt.Fprintf(
		&b,
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMessage-ID: %s\r\nMIME-Version: 1.0\r\nContent-Type: multipart/alternative; boundary=%q\r\n\r\n",
		from.String(),
		to.String(),
		mime.BEncoding.Encode("utf-8", r.Subject),
		time.Now().Format(time.RFC1123Z),
		r.MessageID,
		w.Boundary(),
	)
	for _, p := range []struct{ kind, body string }{{"plain", plain}, {"html", html}} {
		part, e := w.CreatePart(
			textproto.MIMEHeader{
				"Content-Type":              {"text/" + p.kind + "; charset=utf-8"},
				"Content-Transfer-Encoding": {"quoted-printable"},
			},
		)
		if e != nil {
			return nil, e
		}
		q := quotedprintable.NewWriter(part)
		if _, e = q.Write([]byte(p.body)); e != nil {
			return nil, e
		}
		if e = q.Close(); e != nil {
			return nil, e
		}
	}
	e = w.Close()
	return b.Bytes(), e
}

type Failure struct {
	Code, Message string
	Permanent     bool
}

func Send(ctx context.Context, cfg config.Config, r *model.MailRecord) *Failure {
	if Validate(cfg) != nil {
		return &Failure{"config", "SMTP 或邮件密钥配置不完整", true}
	}
	body, e := message(cfg, r)
	if e != nil {
		return &Failure{"content", "邮件生成失败，请检查密钥后重新发送", true}
	}
	stage, e := deliver(ctx, cfg.SMTP, r, body)
	if e == nil {
		return nil
	}
	var smtpErr *textproto.Error
	if errors.As(e, &smtpErr) {
		return &Failure{
			strconv.Itoa(smtpErr.Code),
			fmt.Sprintf("SMTP %s失败（%d）", stage, smtpErr.Code),
			smtpErr.Code >= 500,
		}
	}
	return &Failure{"transport", "SMTP " + stage + "失败，请检查网络及 TLS 配置", false}
}

func deliver(
	ctx context.Context,
	s config.SMTPConfig,
	r *model.MailRecord,
	body []byte,
) (string, error) {
	deadline := time.Now().Add(30 * time.Second)
	d := tls.Dialer{
		NetDialer: &net.Dialer{Deadline: deadline},
		Config:    &tls.Config{ServerName: s.Host, MinVersion: tls.VersionTLS12},
	}
	conn, e := d.DialContext(ctx, "tcp", net.JoinHostPort(s.Host, strconv.Itoa(s.Port)))
	if e != nil {
		return "连接", e
	}
	defer conn.Close()
	if e = conn.SetDeadline(deadline); e != nil {
		return "连接", e
	}
	c, e := smtp.NewClient(conn, s.Host)
	if e != nil {
		return "握手", e
	}
	defer c.Close()
	if e = c.Auth(smtp.PlainAuth("", s.Username, s.Password, s.Host)); e != nil {
		return "认证", e
	}
	if e = c.Mail(r.Sender); e != nil {
		return "发件地址校验", e
	}
	if e = c.Rcpt(r.Recipient); e != nil {
		return "收件地址校验", e
	}
	w, e := c.Data()
	if e != nil {
		return "发送", e
	}
	if _, e = w.Write(body); e != nil {
		return "发送", e
	}
	if e = w.Close(); e != nil {
		return "提交", e
	}
	_ = c.Quit()
	return "", nil
}
