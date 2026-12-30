package mail

import (
	"bytes"
	"encoding/base64"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"strings"
	"testing"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/enums"
)

func TestActivationMessage(t *testing.T) {
	cfg := config.Config{
		MailEncryptionKey: base64.StdEncoding.EncodeToString(make([]byte, 32)),
		PublicWebURL:      "https://app.example.com",
	}
	config.SetCurrent(&cfg)
	t.Cleanup(func() { config.SetCurrent(nil) })
	r := model.MailRecord{
		Sender:    "from@example.com",
		Recipient: "to@example.com",
		Subject:   "激活",
		MessageID: "<123@example.com>",
		Content:   `{"title":"<示例>","action":"启用"}`,
	}
	const token = "test-credential"
	if err := Seal(&r, token); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(r.PayloadEncrypted, token) {
		t.Fatal("credential in plaintext")
	}
	raw, err := message(&r)
	if err != nil {
		t.Fatal(err)
	}
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	_, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	if err != nil {
		t.Fatal(err)
	}
	parts := multipart.NewReader(msg.Body, params["boundary"])
	for _, kind := range []string{"plain", "html"} {
		part, err := parts.NextPart()
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(part)
		if err != nil || !strings.Contains(part.Header.Get("Content-Type"), kind) ||
			!strings.Contains(string(body), "https://app.example.com/activate#token="+token) {
			t.Fatal("invalid activation part", kind, err)
		}
		if kind == "html" && strings.Contains(string(body), "<示例>") {
			t.Fatal("unescaped title")
		}
	}
	r.Recipient = "different@example.com"
	if _, err = message(&r); err == nil {
		t.Fatal("recipient changed")
	}
	preview, _, err := Render(Content{Action: "启用"}, "")
	if err != nil || strings.Contains(preview, "href=") {
		t.Fatal("active preview link", err)
	}
}

func TestServiceMessage(t *testing.T) {
	config.SetCurrent(&config.Config{PublicWebURL: "https://app.example.test/"})
	t.Cleanup(func() { config.SetCurrent(nil) })
	for _, kind := range []enums.MailType{enums.MailTypeTrialApproved, enums.MailTypeProActivated} {
		raw, err := message(
			&model.MailRecord{
				Type:      kind,
				Sender:    "from@example.test",
				Recipient: "to@example.test",
				Content:   `{"action":"进入组织管理端"}`,
			},
		)
		if err != nil {
			t.Fatal(err)
		}
		msg, err := mail.ReadMessage(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		_, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
		if err != nil {
			t.Fatal(err)
		}
		parts := multipart.NewReader(msg.Body, params["boundary"])
		for range 2 {
			part, err := parts.NextPart()
			if err != nil {
				t.Fatal(err)
			}
			body, err := io.ReadAll(part)
			if err != nil || !bytes.Contains(body, []byte("https://app.example.test/dashboard")) {
				t.Fatal(string(body), err)
			}
		}
	}
}
