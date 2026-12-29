package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
	"github.com/subosito/gotenv"
)

type ScormConfig struct {
	TokenKey     string `yaml:"tokenKey"     env:"SCORM_TOKEN_KEY"      json:"-"`
	PlayerOrigin string `yaml:"playerOrigin" env:"SCORM_PLAYER_ORIGIN"`
	MaxUploadMB  int64  `yaml:"maxUploadMB"  env:"SCORM_MAX_UPLOAD_MB"           default:"500"`
	MaxExtractMB int64  `yaml:"maxExtractMB" env:"SCORM_MAX_EXTRACT_MB"          default:"2048"`
	MaxFiles     int    `yaml:"maxFiles"     env:"SCORM_MAX_FILES"               default:"10000"`
	Workers      int    `yaml:"workers"      env:"SCORM_WORKERS"                 default:"2"`
}

type CertificateImageConfig struct {
	Endpoint string `yaml:"endpoint" env:"AI_IMAGE_ENDPOINT"`
	Model    string `yaml:"model"    env:"AI_IMAGE_MODEL"`
	APIKey   string `yaml:"apiKey"   env:"AI_IMAGE_API_KEY"  json:"-"`
}

type SMTPConfig struct {
	Host     string `yaml:"host"     env:"SMTP_HOST"`
	Port     int    `yaml:"port"     env:"SMTP_PORT"      default:"465"`
	Username string `yaml:"username" env:"SMTP_USERNAME"`
	Password string `yaml:"password" env:"SMTP_PASSWORD"                 json:"-"`
	From     string `yaml:"from"     env:"SMTP_FROM"`
	FromName string `yaml:"fromName" env:"SMTP_FROM_NAME" default:"青禾学院"`
}
type Config struct {
	SMTP              SMTPConfig `yaml:"smtp"`
	CloudRegistration bool       `yaml:"cloudRegistration" env:"CLOUD_REGISTRATION"`
	PublicWebURL      string     `yaml:"publicWebUrl"      env:"PUBLIC_WEB_URL"`
	MailEncryptionKey string     `yaml:"mailEncryptionKey" env:"MAIL_ENCRYPTION_KEY" json:"-"`

	CertificateImage CertificateImageConfig `yaml:"certificateImage"`
	Scorm            ScormConfig            `yaml:"scorm"`
	Agent            AgentConfig            `yaml:"agent"`
	Storage          StorageConfig          `yaml:"storage"`
	AppEnv           string                 `yaml:"appEnv"           env:"APP_ENV" default:"development"`
	Server           ServerConfig           `yaml:"server"`
	DB               DBConfig               `yaml:"db"`
	Logger           LoggerConfig           `yaml:"logger"`
	Auth             AuthConfig             `yaml:"auth"`
}

type LoggerConfig struct {
	Level     string `yaml:"level"     env:"LOGGER_LEVEL"      default:"info"`
	Format    string `yaml:"format"    env:"LOGGER_FORMAT"     default:"json"`
	AddSource bool   `yaml:"addSource" env:"LOGGER_ADD_SOURCE"`
}

type StorageConfig struct {
	Provider string             `yaml:"provider" env:"STORAGE_PROVIDER" default:"local"`
	OSS      OSSStorageConfig   `yaml:"oss"`
	Local    LocalStorageConfig `yaml:"local"`
}

type OSSStorageConfig struct {
	AccessID     string `yaml:"accessId"     env:"STORAGE_OSS_ACCESS_ID"`
	AccessSecret string `yaml:"accessSecret" env:"STORAGE_OSS_ACCESS_SECRET"`
	Region       string `yaml:"region"       env:"STORAGE_OSS_REGION"`
	Bucket       string `yaml:"bucket"       env:"STORAGE_OSS_BUCKET"`
	Endpoint     string `yaml:"endpoint"     env:"STORAGE_OSS_ENDPOINT"`
	CNAME        bool   `yaml:"cname"        env:"STORAGE_OSS_CNAME"`
}

type LocalStorageConfig struct {
	Dir string `yaml:"dir" env:"STORAGE_LOCAL_DIR,ATTACHMENT_DIR" default:"data/attachments"`
}

type ServerConfig struct {
	Host                     string `yaml:"host"                     env:"SERVER_HOST"                        default:"0.0.0.0"`
	Port                     int    `yaml:"port"                     env:"SERVER_PORT"                        default:"8080"`
	ReadHeaderTimeoutSeconds int    `yaml:"readHeaderTimeoutSeconds" env:"SERVER_READ_HEADER_TIMEOUT_SECONDS" default:"10"`
}

type DBConfig struct {
	Type                   string `yaml:"type"                   env:"DB_TYPE"                       default:"postgres"`
	DSN                    string `yaml:"dsn"                    env:"DB_DSN"`
	MaxIdleConns           int    `yaml:"maxIdleConns"           env:"DB_MAX_IDLE_CONNS"             default:"5"`
	MaxOpenConns           int    `yaml:"maxOpenConns"           env:"DB_MAX_OPEN_CONNS"             default:"20"`
	ConnMaxIdleTimeSeconds int    `yaml:"connMaxIdleTimeSeconds" env:"DB_CONN_MAX_IDLE_TIME_SECONDS" default:"300"`
	ConnMaxLifetimeSeconds int    `yaml:"connMaxLifetimeSeconds" env:"DB_CONN_MAX_LIFETIME_SECONDS"  default:"1800"`
}

type AuthConfig struct {
	ExternalLoginOrigin string             `yaml:"externalLoginOrigin" env:"AUTH_EXTERNAL_LOGIN_ORIGIN"`
	ExternalLoginKey    string             `yaml:"externalLoginKey"    env:"AUTH_EXTERNAL_LOGIN_KEY"`
	InitialAdmin        InitialAdminConfig `yaml:"initialAdmin"`
	SessionTTLHours     int                `yaml:"sessionTTLHours"     env:"AUTH_SESSION_TTL_HOURS"     default:"24"`
}

type InitialAdminConfig struct {
	Username string `yaml:"username" env:"AUTH_INITIAL_ADMIN_USERNAME"`
	Password string `yaml:"password" env:"AUTH_INITIAL_ADMIN_PASSWORD"`
	Email    string `yaml:"email"    env:"AUTH_INITIAL_ADMIN_EMAIL"`
}

func Load(path string) (Config, error) {
	loadDotEnv(path)

	v := viper.New()
	bindConfig(v, reflect.TypeFor[Config](), "")

	if strings.TrimSpace(path) != "" {
		v.SetConfigFile(path)
		v.SetConfigType("yaml")
		if err := v.ReadInConfig(); err != nil {
			var configFileNotFoundError viper.ConfigFileNotFoundError
			if !os.IsNotExist(err) && !errors.As(err, &configFileNotFoundError) {
				return Config{}, err
			}
		}
	}

	cfg := Config{}
	if err := v.Unmarshal(&cfg, func(d *mapstructure.DecoderConfig) {
		d.TagName = "yaml"
	}); err != nil {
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

func bindConfig(v *viper.Viper, typ reflect.Type, prefix string) {
	for i := range typ.NumField() {
		field := typ.Field(i)
		key := prefix + field.Tag.Get("yaml")
		if field.Type.Kind() == reflect.Struct {
			bindConfig(v, field.Type, key+".")
			continue
		}
		if value, ok := field.Tag.Lookup("default"); ok {
			v.SetDefault(key, value)
		}
		if env := field.Tag.Get("env"); env != "" {
			// 多个环境变量按声明顺序匹配，旧名称放在最后。
			for name := range strings.SplitSeq(env, ",") {
				v.MustBindEnv(key, name)
			}
		}
	}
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
