package scorm

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"learnify/server/internal/config"
	"learnify/server/internal/storage"
)

// Keep the URL and the CSP header (which repeats the URL) bounded.
const maxTokenLen = 3072

type Session struct {
	ItemCount                                  int
	PriorSeconds                               int64
	User, Origin, Version                      string
	Enrollment, Chapter, Package, Organization uint64
	ItemID, Entry                              string
	Review                                     bool
	Location                                   storage.Location
	Expiry                                     int64
}

func tokenCipher(cfg config.ScormConfig) (cipher.AEAD, error) {
	key, err := cfg.TokenKeyBytes()
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

func Start(s Session) (string, error) {
	return seal(config.Scorm(), s, time.Now())
}

func seal(cfg config.ScormConfig, s Session, now time.Time) (string, error) {
	aead, err := tokenCipher(cfg)
	if err != nil {
		return "", err
	}
	s.Expiry = now.Add(4 * time.Hour).Unix()
	data, err := json.Marshal(s)
	if err != nil {
		return "", err
	}
	if base64.RawURLEncoding.EncodedLen(len(data)+aead.Overhead()) > maxTokenLen {
		return "", errors.New("课件播放凭证过长，请缩短课件入口路径或启动参数")
	}
	encrypted := aead.Seal(nil, nil, data, []byte("learnify/scorm/v1:"+cfg.PlayerOrigin))
	return base64.RawURLEncoding.EncodeToString(encrypted), nil
}

func Lookup(token string) (Session, bool) {
	return openToken(config.Scorm(), token, time.Now())
}

func openToken(cfg config.ScormConfig, token string, now time.Time) (Session, bool) {
	if cfg.PlayerOrigin == "" || len(token) == 0 || len(token) > maxTokenLen ||
		strings.ContainsAny(token, "\r\n") {
		return Session{}, false
	}
	encrypted, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil {
		return Session{}, false
	}
	aead, err := tokenCipher(cfg)
	if err != nil {
		return Session{}, false
	}
	data, err := aead.Open(nil, nil, encrypted, []byte("learnify/scorm/v1:"+cfg.PlayerOrigin))
	var s Session
	if err != nil || json.Unmarshal(data, &s) != nil || now.Unix() >= s.Expiry {
		return Session{}, false
	}
	return s, true
}
