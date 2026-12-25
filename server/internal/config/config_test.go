package config

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

func TestPlatformAdminEnvironment(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("auth:\n  initialAdmin:\n    username: yaml-admin\n    password: yaml-password-123\n    email: yaml@example.com\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Auth.InitialAdmin.Username != "yaml-admin" {
		t.Fatal("platform administrator username was not loaded from YAML")
	}
	t.Setenv("AUTH_INITIAL_ADMIN_USERNAME", "env-admin")
	t.Setenv("AUTH_INITIAL_ADMIN_PASSWORD", "env-password-123")
	t.Setenv("AUTH_INITIAL_ADMIN_EMAIL", "env@example.com")
	cfg, err = Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Auth.InitialAdmin.Username != "env-admin" ||
		cfg.Auth.InitialAdmin.Password != "env-password-123" ||
		cfg.Auth.InitialAdmin.Email != "env@example.com" {
		t.Fatal("platform admin environment did not override YAML")
	}
}

func TestStorageConfig(t *testing.T) {
	for _, key := range []string{
		"STORAGE_PROVIDER", "STORAGE_LOCAL_DIR", "ATTACHMENT_DIR",
		"STORAGE_OSS_ACCESS_ID", "STORAGE_OSS_ACCESS_SECRET", "STORAGE_OSS_REGION",
		"STORAGE_OSS_BUCKET", "STORAGE_OSS_ENDPOINT", "STORAGE_OSS_CNAME",
	} {
		t.Setenv(key, "")
	}
	t.Setenv("ENV_FILE", filepath.Join(t.TempDir(), "absent.env"))
	load := func(yaml string) StorageConfig {
		t.Helper()
		path := filepath.Join(t.TempDir(), "config.yaml")
		if err := os.WriteFile(path, []byte(yaml), 0600); err != nil {
			t.Fatal(err)
		}
		cfg, err := Load(path)
		if err != nil {
			t.Fatal(err)
		}
		return cfg.Storage
	}

	if cfg := load("{}"); cfg.Provider != "local" || cfg.Local.Dir != "data/attachments" {
		t.Fatal("default local storage settings were not loaded")
	}
	if cfg := load("storageProvider: local\nattachmentDir: /legacy"); cfg.Local.Dir != "/legacy" {
		t.Fatal("legacy storage settings were not loaded")
	}

	const yaml = `attachmentDir: /legacy
storageProvider: local
storage:
  provider: oss
  local:
    dir: /local
  oss:
    accessId: yaml-id
    accessSecret: yaml-secret
    region: cn-hangzhou
    bucket: learnify
    endpoint: files.example.com
    cname: true
`
	cfg := load(yaml)
	want := OSSStorageConfig{
		AccessID: "yaml-id", AccessSecret: "yaml-secret", Region: "cn-hangzhou",
		Bucket: "learnify", Endpoint: "files.example.com", CNAME: true,
	}
	if cfg.Provider != "oss" || cfg.Local.Dir != "/local" || cfg.OSS != want {
		t.Fatal("nested storage settings were not loaded")
	}

	t.Setenv("STORAGE_PROVIDER", "local")
	t.Setenv("ATTACHMENT_DIR", "/env-legacy")
	if cfg = load(yaml); cfg.Provider != "local" || cfg.Local.Dir != "/env-legacy" {
		t.Fatal("existing storage environment variables did not override YAML")
	}
	t.Setenv("STORAGE_LOCAL_DIR", "/env-local")
	t.Setenv("STORAGE_OSS_ACCESS_ID", "env-id")
	t.Setenv("STORAGE_OSS_ACCESS_SECRET", "env-secret")
	t.Setenv("STORAGE_OSS_REGION", "cn-shanghai")
	t.Setenv("STORAGE_OSS_BUCKET", "env-bucket")
	t.Setenv("STORAGE_OSS_ENDPOINT", "oss-cn-shanghai-internal.aliyuncs.com")
	t.Setenv("STORAGE_OSS_CNAME", "false")
	want = OSSStorageConfig{
		AccessID: "env-id", AccessSecret: "env-secret", Region: "cn-shanghai",
		Bucket: "env-bucket", Endpoint: "oss-cn-shanghai-internal.aliyuncs.com",
	}
	if cfg = load(yaml); cfg.Local.Dir != "/env-local" || cfg.OSS != want {
		t.Fatal("storage environment variables did not override YAML")
	}
}

func TestExternalLoginEnvironment(t *testing.T) {
	t.Setenv("AUTH_EXTERNAL_LOGIN_ORIGIN", "https://learnify.example")
	t.Setenv("AUTH_EXTERNAL_LOGIN_KEY", "test-key")
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Auth.ExternalLoginOrigin != "https://learnify.example" ||
		cfg.Auth.ExternalLoginKey != "test-key" {
		t.Fatal("external login environment variables were not loaded")
	}
}

func TestAgentLimits(t *testing.T) {
	t.Setenv("AGENT_TOKEN", "test-token")

	t.Setenv("ENV_FILE", filepath.Join(t.TempDir(), "absent"))
	t.Setenv("AI_AGENT_MAX_EXAM_CALLS", "123")
	t.Setenv("AI_AGENT_MAX_TOKENS", "12500")
	t.Setenv("AI_AGENT_MAX_MINUTES", "-1")
	t.Setenv("AI_AGENT_WORKSPACE_MIB", "64")
	cfg, e := Load("")
	if e != nil {
		t.Fatal(e)
	}
	if cfg.Agent.Token != "test-token" {
		t.Fatal("missing token")
	}
	if cfg.Agent.MaxExamCalls != 123 || cfg.Agent.MaxTokens != 12500 ||
		cfg.Agent.MaxMinutes != 45 ||
		cfg.Agent.WorkspaceMiB != 64 {
		t.Fatal(cfg.Agent)
	}
}

func TestScormOptions(t *testing.T) {
	t.Setenv("ENV_FILE", "/dev/null")
	t.Setenv("SCORM_PLAYER_ORIGIN", "")
	t.Setenv("SCORM_TOKEN_KEY", "")
	cfg, err := Load("")
	if err != nil || cfg.Scorm.PlayerOrigin != "" {
		t.Fatal("unexpected SCORM activation", err)
	}
	t.Setenv("SCORM_PLAYER_ORIGIN", "https://player.example/")
	for _, key := range []string{"", "invalid!", base64.StdEncoding.EncodeToString(make([]byte, 16))} {
		t.Setenv("SCORM_TOKEN_KEY", key)
		if _, err := Load(""); err == nil {
			t.Error("accepted invalid SCORM key")
		}
	}
	t.Setenv("SCORM_TOKEN_KEY", base64.StdEncoding.EncodeToString(make([]byte, 32)))
	t.Setenv("SCORM_MAX_UPLOAD_MB", "200")
	cfg, err = Load("")
	if err != nil || cfg.Scorm.PlayerOrigin != "https://player.example" ||
		cfg.Scorm.MaxUploadMB != 200 ||
		cfg.Scorm.Workers != 2 {
		t.Fatal("unexpected SCORM config", err)
	}
	for _, v := range []string{"http://player.example", "https://player.example/path", "https://*.example", "https://user@player.example"} {
		t.Setenv("SCORM_PLAYER_ORIGIN", v)
		if _, err = Load(""); err == nil {
			t.Error(v)
		}
	}
}
