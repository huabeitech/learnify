package scorm

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"learnify/server/internal/config"
)

func TestPlaybackToken(t *testing.T) {
	cfg := config.ScormConfig{
		PlayerOrigin: "https://player.example",
		TokenKey:     base64.StdEncoding.EncodeToString(make([]byte, 32)),
	}
	now := time.Unix(1893456000, 0)
	want := Session{
		User:         "learner",
		Enrollment:   1,
		Chapter:      2,
		Organization: 3,
		Package:      4,
		ItemID:       "a",
		Entry:        "index.html",
		Review:       true,
		PriorSeconds: 42,
	}
	token, err := seal(cfg, want, now)
	if err != nil {
		t.Fatal(err)
	}
	want.Expiry = now.Add(4 * time.Hour).Unix()
	if got, ok := openToken(cfg, token, now.Add(4*time.Hour-time.Second)); !ok || got != want {
		t.Fatal("session did not round trip")
	}
	if _, ok := openToken(cfg, token, now.Add(4*time.Hour)); ok {
		t.Fatal("expired token")
	}
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		t.Fatal(err)
	}
	raw[0] ^= 1
	for _, bad := range []string{"", token + "\n", "!", token[:10], strings.Repeat("a", maxTokenLen+1), base64.RawURLEncoding.EncodeToString(raw)} {
		if _, ok := openToken(cfg, bad, now); ok {
			t.Fatal("accepted invalid token")
		}
	}
	other := cfg
	other.PlayerOrigin = "https://other.example"
	if _, ok := openToken(other, token, now); ok {
		t.Fatal("accepted another player origin")
	}
	other = cfg
	other.TokenKey = base64.StdEncoding.EncodeToString([]byte(strings.Repeat("x", 32)))
	if _, ok := openToken(other, token, now); ok {
		t.Fatal("accepted another key")
	}
	want.Entry = strings.Repeat("x", maxTokenLen)
	if _, err := seal(cfg, want, now); err == nil {
		t.Fatal("issued oversized token")
	}
}
