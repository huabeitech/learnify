package storage

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"net/url"
	"strings"
	"sync"

	"learnify/server/internal/config"

	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss/credentials"
)

type ossStore struct {
	client *oss.Client
	bucket string
}

var ossStores struct {
	sync.Mutex
	config config.OSSStorageConfig
	store  *ossStore
}

func configuredOSS() (*ossStore, error) {
	cfg := config.Current().Storage.OSS
	ossStores.Lock()
	defer ossStores.Unlock()
	if ossStores.store != nil && ossStores.config == cfg {
		return ossStores.store, nil
	}
	if cfg.AccessID == "" || cfg.AccessSecret == "" || cfg.Region == "" || cfg.Bucket == "" {
		return nil, errors.New("storage.oss requires accessId, accessSecret, region and bucket")
	}
	if cfg.CNAME && cfg.Endpoint == "" {
		return nil, errors.New("storage.oss.endpoint is required when cname is enabled")
	}
	sdkConfig := oss.LoadDefaultConfig().
		WithRegion(cfg.Region).
		WithCredentialsProvider(credentials.NewStaticCredentialsProvider(cfg.AccessID, cfg.AccessSecret)).
		WithUseCName(cfg.CNAME)
	if cfg.Endpoint != "" {
		endpoint := cfg.Endpoint
		if !strings.Contains(endpoint, "://") {
			endpoint = "https://" + endpoint
		}
		u, err := url.Parse(endpoint)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") ||
			u.Hostname() == "" || u.User != nil || u.ForceQuery || u.RawQuery != "" ||
			u.Fragment != "" || (u.Path != "" && u.Path != "/") {
			return nil, errors.New("storage.oss.endpoint must be an HTTP(S) origin")
		}
		sdkConfig.WithEndpoint(u.Scheme + "://" + u.Host)
	}
	store := &ossStore{client: oss.NewClient(sdkConfig), bucket: cfg.Bucket}
	ossStores.config, ossStores.store = cfg, store
	return store, nil
}

func (s *ossStore) Write(ctx context.Context, key string, data []byte) error {
	return s.WriteStream(ctx, key, bytes.NewReader(data), int64(len(data)))
}
func (s *ossStore) WriteStream(ctx context.Context, key string, src io.Reader, size int64) error {
	if err := validateKey(key); err != nil {
		return err
	}
	_, err := s.client.PutObject(ctx, &oss.PutObjectRequest{
		Bucket: oss.Ptr(s.bucket),
		Key:    oss.Ptr(key),
		Body:   src, ContentLength: oss.Ptr(size), ForbidOverwrite: oss.Ptr("true"),
	})
	return err
}

func (s *ossStore) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if err := validateKey(key); err != nil {
		return nil, err
	}
	result, err := s.client.GetObject(ctx, &oss.GetObjectRequest{
		Bucket: oss.Ptr(s.bucket),
		Key:    oss.Ptr(key),
	})
	if err != nil {
		var serviceErr *oss.ServiceError
		if errors.As(err, &serviceErr) && serviceErr.Code == "NoSuchKey" {
			return nil, errors.Join(fs.ErrNotExist, err)
		}
		return nil, err
	}
	return result.Body, nil
}

func (s *ossStore) Delete(ctx context.Context, key string) error {
	if err := validateKey(key); err != nil {
		return err
	}
	_, err := s.client.DeleteObject(ctx, &oss.DeleteObjectRequest{
		Bucket: oss.Ptr(s.bucket),
		Key:    oss.Ptr(key),
	})
	return err
}
