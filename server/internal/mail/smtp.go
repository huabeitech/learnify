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
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"

	"github.com/google/uuid"
)

func encryption() (cipher.AEAD, error) {
	k, err := base64.StdEncoding.DecodeString(config.Current().MailEncryptionKey)
	if err != nil || len(k) != 32 {
		return nil, errors.New("请配置有效的邮件加密密钥")
	}
	block, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

func ValidateSMTP() error {
	s := config.Current().SMTP
	invalid := func(msg string) error { return httpx.NewError(httpx.CodeInvalidParam, msg) }
	if s.Host == "" || s.Password == "" || s.Username == "" || s.Port < 1 || s.Port > 65535 {
		return invalid("SMTP 邮件服务未配置完整，请联系系统管理员")
	}
	from, e := mail.ParseAddress(s.From)
	if e != nil || from.Address != s.From || strings.ContainsAny(s.FromName, "\r\n") {
		return invalid("SMTP 发件人配置无效")
	}
	return nil
}

func Validate() error {
	if err := ValidateDashboard(); err != nil {
		return err
	}
	if _, err := encryption(); err != nil {
		return httpx.NewError(httpx.CodeInvalidParam, err.Error())
	}
	return nil
}

func ValidateDashboard() error {
	if err := ValidateSMTP(); err != nil {
		return err
	}
	cfg := config.Current()
	invalid := func(msg string) error { return httpx.NewError(httpx.CodeInvalidParam, msg) }
	u, e := url.Parse(cfg.PublicWebURL)
	if e != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" ||
		u.Path != "" && u.Path != "/" ||
		(u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1") && cfg.AppEnv == "development")) {
		return invalid("请配置有效的系统访问地址 PUBLIC_WEB_URL")
	}

	return nil
}

func Seal(r *model.MailRecord, token string) error {
	a, e := encryption()
	if e != nil {
		return e
	}
	link := strings.TrimRight(config.Current().PublicWebURL, "/") + "/activate#token=" + token
	r.PayloadEncrypted = base64.StdEncoding.EncodeToString(
		a.Seal(nil, nil, []byte(link), []byte(r.MessageID+r.Recipient)),
	)
	return nil
}

func message(r *model.MailRecord) ([]byte, error) {
	var content Content
	if err := json.Unmarshal([]byte(r.Content), &content); err != nil {
		return nil, err
	}
	switch r.Type {
	case enums.MailTypeTrialApproved, enums.MailTypeProActivated:
		return encodeMessage(
			r,
			content,
			strings.TrimRight(config.Current().PublicWebURL, "/")+"/dashboard",
		)
	case enums.MailTypeTrialRejected:
		return encodeMessage(r, content, "")
	}
	a, e := encryption()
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
	return encodeMessage(r, content, string(link))
}

func SendVerificationCode(
	ctx context.Context,
	purpose enums.EmailVerificationPurpose,
	email, code string,
) error {
	var subject, title, intro string
	switch purpose {
	case enums.EmailVerificationPurposeRegister:
		subject, title, intro = "青禾学院注册验证码", "验证注册邮箱", "你正在注册青禾学院免费版。"
	case enums.EmailVerificationPurposeInvitation:
		subject, title, intro = "青禾学院学员邀请验证码", "验证学员邮箱", "你正在通过邀请加入青禾学院的组织。"
	case enums.EmailVerificationPurposeChangeEmail:
		subject, title, intro = "青禾学院邮箱验证码", "验证新邮箱", "你正在为青禾学院账号绑定新邮箱。"
	default:
		return errors.New("不支持的邮箱验证用途")
	}
	return sendAccountMessage(ctx, email, subject, "", Content{
		Title: title, Intro: intro + "请在 10 分钟内输入以下验证码。",
		Highlight: &Field{Label: "验证码", Value: code}, Note: "请勿将验证码告知他人。如非本人操作，请忽略此邮件。",
	})
}

func SendPasswordReset(ctx context.Context, email, ticket string) error {
	link := strings.TrimRight(
		config.Current().PublicWebURL,
		"/",
	) + "/reset-password#" + ticket
	return sendAccountMessage(ctx, email, "【青禾学院】重置登录密码", link, Content{
		Title: "重置登录密码", Intro: "请在 30 分钟内点击下方按钮设置新密码。链接仅可使用一次。", Action: "重置密码", Note: "如非本人操作，请忽略此邮件，你的密码不会发生变化。",
	})
}

func SendPasswordChanged(ctx context.Context, email string) error {
	if err := ValidateSMTP(); err != nil {
		return err
	}
	return sendAccountMessage(ctx, email, "【青禾学院】登录密码已重置", "", Content{
		Title: "登录密码已重置", Intro: "你的登录密码已重置，所有设备均需重新登录。", Note: "如非本人操作，请立即联系组织管理员。",
	})
}

func sendAccountMessage(ctx context.Context, email, subject, link string, content Content) error {
	cfg := config.Current().SMTP
	record := &model.MailRecord{
		Recipient: email, Sender: cfg.From, SenderName: cfg.FromName,
		Subject: subject, MessageID: "<" + uuid.NewString() + "@" + strings.SplitN(cfg.From, "@", 2)[1] + ">",
	}
	body, err := encodeMessage(record, content, link)
	if err != nil {
		return err
	}
	_, err = deliver(ctx, record, body)
	return err
}

func encodeMessage(r *model.MailRecord, content Content, link string) ([]byte, error) {
	html, plain, e := Render(content, link)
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

func Send(ctx context.Context, r *model.MailRecord) *Failure {
	validate := Validate
	switch r.Type {
	case enums.MailTypeTrialApproved, enums.MailTypeProActivated:
		validate = ValidateDashboard
	case enums.MailTypeTrialRejected:
		validate = ValidateSMTP
	}
	if validate() != nil {
		return &Failure{"config", "SMTP 或邮件密钥配置不完整", true}
	}
	body, e := message(r)
	if e != nil {
		return &Failure{"content", "邮件生成失败，请检查密钥后重新发送", true}
	}
	stage, e := deliver(ctx, r, body)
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
	r *model.MailRecord,
	body []byte,
) (string, error) {
	s := config.Current().SMTP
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
