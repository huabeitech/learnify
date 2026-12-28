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

	const yaml = `storage:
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

func TestConfigSources(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	t.Setenv("ENV_FILE", filepath.Join(dir, "missing.env"))
	t.Setenv("ATTACHMENT_DIR", "")
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	env := map[string]string{
		"APP_ENV":                            "test",
		"SERVER_HOST":                        "localhost",
		"SERVER_PORT":                        "9090",
		"SERVER_READ_HEADER_TIMEOUT_SECONDS": "15",
		"DB_TYPE":                            "sqlite",
		"DB_DSN":                             "test.db",
		"DB_MAX_IDLE_CONNS":                  "2",
		"DB_MAX_OPEN_CONNS":                  "8",
		"DB_CONN_MAX_IDLE_TIME_SECONDS":      "60",
		"DB_CONN_MAX_LIFETIME_SECONDS":       "600",
		"LOGGER_LEVEL":                       "debug",
		"LOGGER_FORMAT":                      "text",
		"LOGGER_ADD_SOURCE":                  "true",
		"AUTH_INITIAL_ADMIN_USERNAME":        "admin",
		"AUTH_INITIAL_ADMIN_PASSWORD":        "password",
		"AUTH_INITIAL_ADMIN_EMAIL":           "admin@example.com",
		"AUTH_SESSION_TTL_HOURS":             "12",
		"AUTH_EXTERNAL_LOGIN_ORIGIN":         "https://login.example",
		"AUTH_EXTERNAL_LOGIN_KEY":            "external",
		"AGENT_TOKEN":                        "agent",
		"AI_AGENT_MAX_CONCURRENT":            "3",
		"AI_AGENT_MAX_MINUTES":               "20",
		"AI_AGENT_MAX_EXAM_CALLS":            "100",
		"AI_AGENT_MAX_MODEL_CALLS":           "101",
		"AI_AGENT_MAX_TOOL_CALLS":            "102",
		"AI_AGENT_MAX_TOKENS":                "50000",
		"AI_AGENT_MAX_PAGES":                 "10",
		"AI_AGENT_WORKSPACE_MIB":             "64",
		"STORAGE_PROVIDER":                   "oss",
		"STORAGE_LOCAL_DIR":                  "/files",
		"STORAGE_OSS_ACCESS_ID":              "id",
		"STORAGE_OSS_ACCESS_SECRET":          "secret",
		"STORAGE_OSS_REGION":                 "region",
		"STORAGE_OSS_BUCKET":                 "bucket",
		"STORAGE_OSS_ENDPOINT":               "files.example",
		"STORAGE_OSS_CNAME":                  "true",
		"SCORM_PLAYER_ORIGIN":                "https://player.example",
		"SCORM_TOKEN_KEY":                    key,
		"SCORM_MAX_UPLOAD_MB":                "20",
		"SCORM_MAX_EXTRACT_MB":               "80",
		"SCORM_MAX_FILES":                    "500",
		"SCORM_WORKERS":                      "4",
	}
	for name := range env {
		t.Setenv(name, "")
	}
	load := func(path string) Config {
		t.Helper()
		cfg, err := Load(path)
		if err != nil {
			t.Fatal(err)
		}
		return cfg
	}
	defaults := load(path)
	if defaults != load("../../config/config.example.yaml") {
		t.Fatal("defaults without a config file differ from config.example.yaml")
	}
	const yaml = `appEnv: test
server: {host: localhost, port: 9090, readHeaderTimeoutSeconds: 15}
db:
  type: sqlite
  dsn: test.db
  maxIdleConns: 2
  maxOpenConns: 8
  connMaxIdleTimeSeconds: 60
  connMaxLifetimeSeconds: 600
logger: {level: debug, format: text, addSource: true}
auth:
  initialAdmin: {username: admin, password: password, email: admin@example.com}
  sessionTTLHours: 12
  externalLoginOrigin: https://login.example
  externalLoginKey: external
agent:
  token: agent
  maxConcurrent: 3
  maxMinutes: 20
  maxExamCalls: 100
  maxModelCalls: 101
  maxToolCalls: 102
  maxTokens: 50000
  maxPages: 10
  workspaceMiB: 64
storage:
  provider: oss
  local: {dir: /files}
  oss:
    accessId: id
    accessSecret: secret
    region: region
    bucket: bucket
    endpoint: files.example
    cname: true
scorm:
  playerOrigin: https://player.example
  maxUploadMB: 20
  maxExtractMB: 80
  maxFiles: 500
  workers: 4
  tokenKey: `
	if err := os.WriteFile(path, []byte(yaml+key), 0600); err != nil {
		t.Fatal(err)
	}
	want := load(path)
	for name, value := range env {
		t.Setenv(name, value)
	}
	for _, source := range []string{"", "../../config/config.example.yaml"} {
		if got := load(source); got != want {
			t.Errorf(
				"environment overrides for %q differ from YAML: got %+v, want %+v",
				source,
				got,
				want,
			)
		}
	}
}

func TestEnvFilePrecedence(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	env := filepath.Join(dir, "custom.env")
	t.Setenv("ENV_FILE", env)
	t.Setenv("SERVER_HOST", "process")
	t.Setenv("SERVER_PORT", "") // 让测试结束时恢复原有环境。
	if err := os.Unsetenv("SERVER_PORT"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(env, []byte("SERVER_PORT=9091\nSERVER_HOST=file\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("server: {port: 9092, host: yaml}"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.Port != 9091 || cfg.Server.Host != "process" {
		t.Fatalf("expected process env > ENV_FILE > YAML, got %+v", cfg.Server)
	}
}

func TestInvalidConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	t.Setenv("ENV_FILE", os.DevNull)
	if err := os.WriteFile(path, []byte("server: ["), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Error("accepted malformed YAML")
	}
	t.Setenv("SERVER_PORT", "abc")
	if _, err := Load(""); err == nil {
		t.Error("accepted invalid SERVER_PORT")
	}
}

func TestCertificateImageEnvironment(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("certificateImage:\n  model: fallback\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AI_IMAGE_ENDPOINT", "https://example.test/v1")
	t.Setenv("AI_IMAGE_MODEL", "test")
	t.Setenv("AI_IMAGE_API_KEY", "dummy")
	c, err := Load(path)
	if err != nil || c.CertificateImage.Model != "test" || c.CertificateImage.APIKey != "dummy" ||
		c.CertificateImage.Endpoint != "https://example.test/v1" {
		t.Fatal("image config", err)
	}
}

func TestMailSettings(t *testing.T) {
	t.Setenv("ENV_FILE", filepath.Join(t.TempDir(), "absent"))
	path := filepath.Join(t.TempDir(), "config.yaml")
	if e := os.WriteFile(path, []byte("smtp:\n  host: local\n"), 0600); e != nil {
		t.Fatal(e)
	}
	for k, v := range map[string]string{"SMTP_HOST": "smtp.example.com", "SMTP_PORT": "465", "SMTP_USERNAME": "test", "SMTP_PASSWORD": "mock", "SMTP_FROM": "support@example.com", "SMTP_FROM_NAME": "test sender", "PUBLIC_WEB_URL": "https://example.com", "MAIL_ENCRYPTION_KEY": "mockkey"} {
		t.Setenv(k, v)
	}
	cfg, e := Load(path)
	if e != nil || cfg.SMTP.Host != "smtp.example.com" || cfg.SMTP.Port != 465 ||
		cfg.SMTP.Username != "test" ||
		cfg.SMTP.Password != "mock" ||
		cfg.SMTP.From != "support@example.com" ||
		cfg.SMTP.FromName != "test sender" ||
		cfg.PublicWebURL != "https://example.com" ||
		cfg.MailEncryptionKey != "mockkey" {
		t.Fatal("邮件环境变量未正确加载", e)
	}
}
