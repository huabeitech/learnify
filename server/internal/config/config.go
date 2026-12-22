package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"strings"
	"time"

	"learnify/server/internal/logging"

	"github.com/spf13/viper"
	"github.com/subosito/gotenv"
)

type ScormConfig struct {
	TokenKey     string `yaml:"tokenKey"     json:"-"`
	PlayerOrigin string `yaml:"playerOrigin"`
	MaxUploadMB  int64  `yaml:"maxUploadMB"`
	MaxExtractMB int64  `yaml:"maxExtractMB"`
	MaxFiles     int    `yaml:"maxFiles"`
	Workers      int    `yaml:"workers"`
}
type Config struct {
	Scorm   ScormConfig    `yaml:"scorm"`
	Agent   AgentConfig    `yaml:"agent"`
	Storage StorageConfig  `yaml:"storage"`
	AppEnv  string         `yaml:"appEnv"`
	Server  ServerConfig   `yaml:"server"`
	DB      DBConfig       `yaml:"db"`
	Logger  logging.Config `yaml:"logger"`
	Auth    AuthConfig     `yaml:"auth"`
}

type StorageConfig struct {
	Provider string             `yaml:"provider"`
	OSS      OSSStorageConfig   `yaml:"oss"`
	Local    LocalStorageConfig `yaml:"local"`
}

type OSSStorageConfig struct {
	AccessID     string `yaml:"accessId"`
	AccessSecret string `yaml:"accessSecret"`
	Region       string `yaml:"region"`
	Bucket       string `yaml:"bucket"`
	Endpoint     string `yaml:"endpoint"`
	CNAME        bool   `yaml:"cname"`
}

type LocalStorageConfig struct {
	Dir string `yaml:"dir"`
}

type ServerConfig struct {
	Host                     string `yaml:"host"`
	Port                     int    `yaml:"port"`
	ReadHeaderTimeoutSeconds int    `yaml:"readHeaderTimeoutSeconds"`
}

type DBConfig struct {
	Type                   string `yaml:"type"`
	DSN                    string `yaml:"dsn"`
	MaxIdleConns           int    `yaml:"maxIdleConns"`
	MaxOpenConns           int    `yaml:"maxOpenConns"`
	ConnMaxIdleTimeSeconds int    `yaml:"connMaxIdleTimeSeconds"`
	ConnMaxLifetimeSeconds int    `yaml:"connMaxLifetimeSeconds"`
}

type AuthConfig struct {
	ExternalLoginOrigin string             `yaml:"externalLoginOrigin"`
	ExternalLoginKey    string             `yaml:"externalLoginKey"`
	InitialAdmin        InitialAdminConfig `yaml:"initialAdmin"`
	SessionTTLHours     int                `yaml:"sessionTTLHours"`
}

type InitialAdminConfig struct {
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Email    string `yaml:"email"`
}

func Load(path string) (Config, error) {
	loadDotEnv(path)

	v := viper.New()
	bindConfigDefaults(v)

	if strings.TrimSpace(path) != "" {
		v.SetConfigFile(path)
		v.SetConfigType("yaml")
	}

	bindEnvironmentVariables(v)
	bindAgent(v)

	if strings.TrimSpace(path) != "" {
		if err := v.ReadInConfig(); err != nil {
			var configFileNotFoundError viper.ConfigFileNotFoundError
			if !os.IsNotExist(err) && !errors.As(err, &configFileNotFoundError) {
				return Config{}, err
			}
		}
	}

	// Existing deployments may still use the old top-level storage keys.
	if !v.InConfig("storage.provider") && v.InConfig("storageProvider") {
		v.SetDefault("storage.provider", v.GetString("storageProvider"))
	}
	if !v.InConfig("storage.local.dir") && v.InConfig("attachmentDir") {
		v.SetDefault("storage.local.dir", v.GetString("attachmentDir"))
	}

	cfg := Config{}
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, err
	}

	if err := cfg.Scorm.validate(); err != nil {
		return Config{}, err
	}
	cfg.Agent = cfg.Agent.Limits()
	return cfg, nil
}

func (c Config) HTTPAddr() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port)
}

func (c Config) ReadHeaderTimeout() time.Duration {
	if c.Server.ReadHeaderTimeoutSeconds <= 0 {
		return 10 * time.Second
	}
	return time.Duration(c.Server.ReadHeaderTimeoutSeconds) * time.Second
}

func (c Config) SessionTTL() time.Duration {
	if c.Auth.SessionTTLHours <= 0 {
		return 24 * time.Hour
	}
	return time.Duration(c.Auth.SessionTTLHours) * time.Hour
}

func loadDotEnv(configPath string) {
	if envFile := os.Getenv("ENV_FILE"); envFile != "" {
		_ = gotenv.Load(envFile)
		return
	}
	_ = gotenv.Load(".env")
	if configPath != "" {
		dir := filepath.Dir(configPath)
		if dir != "." && dir != "" {
			_ = gotenv.Load(filepath.Join(dir, ".env"))
		}
	}
}

func bindConfigDefaults(v *viper.Viper) {
	v.SetDefault("scorm.playerOrigin", "")
	v.SetDefault("scorm.tokenKey", "")
	v.SetDefault("scorm.maxUploadMB", 500)
	v.SetDefault("scorm.maxExtractMB", 2048)
	v.SetDefault("scorm.maxFiles", 10000)
	v.SetDefault("scorm.workers", 2)
	v.SetDefault("storage.provider", "local")
	v.SetDefault("storage.local.dir", "data/attachments")
	v.SetDefault("storage.oss.accessId", "")
	v.SetDefault("storage.oss.accessSecret", "")
	v.SetDefault("storage.oss.region", "")
	v.SetDefault("storage.oss.bucket", "")
	v.SetDefault("storage.oss.endpoint", "")
	v.SetDefault("storage.oss.cname", false)
	v.SetDefault("appEnv", "development")
	v.SetDefault("server.host", "0.0.0.0")
	v.SetDefault("server.port", 8080)
	v.SetDefault("server.readHeaderTimeoutSeconds", 10)
	v.SetDefault("db.type", "postgres")
	v.SetDefault("db.dsn", "")
	v.SetDefault("db.maxIdleConns", 5)
	v.SetDefault("db.maxOpenConns", 20)
	v.SetDefault("db.connMaxIdleTimeSeconds", 300)
	v.SetDefault("db.connMaxLifetimeSeconds", 1800)
	v.SetDefault("logger.level", "info")
	v.SetDefault("logger.format", "json")
	v.SetDefault("logger.addSource", false)
	v.SetDefault("auth.initialAdmin.username", "")
	v.SetDefault("auth.initialAdmin.password", "")
	v.SetDefault("auth.initialAdmin.email", "")
	v.SetDefault("auth.sessionTTLHours", 24)
	v.SetDefault("auth.externalLoginOrigin", "")
	v.SetDefault("auth.externalLoginKey", "")
}

func bindEnvironmentVariables(v *viper.Viper) {
	_ = v.BindEnv("scorm.playerOrigin", "SCORM_PLAYER_ORIGIN")
	_ = v.BindEnv("scorm.tokenKey", "SCORM_TOKEN_KEY")
	_ = v.BindEnv("scorm.maxUploadMB", "SCORM_MAX_UPLOAD_MB")
	_ = v.BindEnv("scorm.maxExtractMB", "SCORM_MAX_EXTRACT_MB")
	_ = v.BindEnv("scorm.maxFiles", "SCORM_MAX_FILES")
	_ = v.BindEnv("scorm.workers", "SCORM_WORKERS")
	_ = v.BindEnv("storage.provider", "STORAGE_PROVIDER")
	_ = v.BindEnv("storage.local.dir", "STORAGE_LOCAL_DIR", "ATTACHMENT_DIR")
	_ = v.BindEnv("storage.oss.accessId", "STORAGE_OSS_ACCESS_ID")
	_ = v.BindEnv("storage.oss.accessSecret", "STORAGE_OSS_ACCESS_SECRET")
	_ = v.BindEnv("storage.oss.region", "STORAGE_OSS_REGION")
	_ = v.BindEnv("storage.oss.bucket", "STORAGE_OSS_BUCKET")
	_ = v.BindEnv("storage.oss.endpoint", "STORAGE_OSS_ENDPOINT")
	_ = v.BindEnv("storage.oss.cname", "STORAGE_OSS_CNAME")
	_ = v.BindEnv("appEnv", "APP_ENV")
	_ = v.BindEnv("server.host", "SERVER_HOST")
	_ = v.BindEnv("server.port", "SERVER_PORT")
	_ = v.BindEnv("server.readHeaderTimeoutSeconds", "SERVER_READ_HEADER_TIMEOUT_SECONDS")
	_ = v.BindEnv("db.type", "DB_TYPE")
	_ = v.BindEnv("db.dsn", "DB_DSN")
	_ = v.BindEnv("db.maxIdleConns", "DB_MAX_IDLE_CONNS")
	_ = v.BindEnv("db.maxOpenConns", "DB_MAX_OPEN_CONNS")
	_ = v.BindEnv("db.connMaxIdleTimeSeconds", "DB_CONN_MAX_IDLE_TIME_SECONDS")
	_ = v.BindEnv("db.connMaxLifetimeSeconds", "DB_CONN_MAX_LIFETIME_SECONDS")
	_ = v.BindEnv("logger.level", "LOGGER_LEVEL")
	_ = v.BindEnv("logger.format", "LOGGER_FORMAT")
	_ = v.BindEnv("logger.addSource", "LOGGER_ADD_SOURCE")
	_ = v.BindEnv("auth.initialAdmin.username", "AUTH_INITIAL_ADMIN_USERNAME")
	_ = v.BindEnv("auth.initialAdmin.password", "AUTH_INITIAL_ADMIN_PASSWORD")
	_ = v.BindEnv("auth.initialAdmin.email", "AUTH_INITIAL_ADMIN_EMAIL")
	_ = v.BindEnv("auth.sessionTTLHours", "AUTH_SESSION_TTL_HOURS")
	_ = v.BindEnv("auth.externalLoginOrigin", "AUTH_EXTERNAL_LOGIN_ORIGIN")
	_ = v.BindEnv("auth.externalLoginKey", "AUTH_EXTERNAL_LOGIN_KEY")
}

func (s *ScormConfig) validate() error {
	s.PlayerOrigin = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(s.PlayerOrigin), "/"))
	if s.PlayerOrigin == "" {
		return nil
	}
	u, err := url.Parse(s.PlayerOrigin)
	if err != nil || u.Hostname() == "" || u.User != nil ||
		u.Scheme+"://"+u.Host != s.PlayerOrigin ||
		(u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || strings.HasSuffix(u.Hostname(), ".localhost") || u.Hostname() == "127.0.0.1"))) ||
		strings.ContainsAny(u.Host, "*;") {
		return errors.New("SCORM_PLAYER_ORIGIN 必须为独立的 HTTPS 域名，本地调试可用 localhost")
	}
	if u.Port() == "443" && u.Scheme == "https" || u.Port() == "80" && u.Scheme == "http" {
		s.PlayerOrigin = u.Scheme + "://" + u.Hostname()
	}
	if _, err := s.TokenKeyBytes(); err != nil {
		return err
	}
	if s.MaxUploadMB < 1 || s.MaxUploadMB > 16384 || s.MaxExtractMB < 1 || s.MaxExtractMB > 65536 ||
		s.MaxFiles < 1 ||
		s.MaxFiles > 100000 ||
		s.Workers < 1 ||
		s.Workers > 16 {
		return errors.New("SCORM 资源限制或并发数无效")
	}
	return nil
}

func (s ScormConfig) TokenKeyBytes() ([]byte, error) {
	key, err := base64.StdEncoding.Strict().DecodeString(strings.TrimSpace(s.TokenKey))
	if err != nil || len(key) != 32 {
		return nil, errors.New("SCORM_TOKEN_KEY 必须是经 Base64 编码的 32 字节密钥")
	}
	return key, nil
}

func Scorm() ScormConfig {
	if current == nil {
		return ScormConfig{}
	}
	return current.Scorm
}
