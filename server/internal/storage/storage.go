package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"learnify/server/internal/config"
)

const (
	Local = "local"
	OSS   = "oss"
)

type Store interface {
	Write(ctx context.Context, key string, data []byte) error
	Open(ctx context.Context, key string) (io.ReadCloser, error)
	OpenSeekable(ctx context.Context, key string) (io.ReadSeekCloser, error)
	Delete(ctx context.Context, key string) error
}

type Location struct {
	Provider  string
	ObjectKey string
}

func Default() (string, Store, error) {
	if _, err := environment(); err != nil {
		return "", nil, err
	}
	kind := config.Current().Storage.Provider
	if kind == "" {
		kind = Local
	}
	store, err := For(kind)
	return kind, store, err
}

func Upload(ctx context.Context, data []byte, options UploadOptions) (Location, error) {
	kind, store, err := Default()
	if err != nil {
		return Location{}, err
	}
	key, err := options.key(time.Now())
	if err != nil {
		return Location{}, err
	}
	location := Location{Provider: kind, ObjectKey: key}
	if err := store.Write(ctx, location.ObjectKey, data); err != nil {
		return Location{}, err
	}
	return location, nil
}

func (l Location) Open(ctx context.Context) (io.ReadCloser, error) {
	store, err := For(l.Provider)
	if err != nil {
		return nil, err
	}
	return store.Open(ctx, l.ObjectKey)
}

func (l Location) Delete(ctx context.Context) error {
	store, err := For(l.Provider)
	if err != nil {
		return err
	}
	return store.Delete(ctx, l.ObjectKey)
}

func For(kind string) (Store, error) {
	switch kind {
	case Local:
		return local{config.Current().Storage.Local.Dir}, nil
	case OSS:
		return configuredOSS(config.Current().Storage.OSS)
	default:
		return nil, fmt.Errorf("unsupported attachment storage %q", kind)
	}
}

type local struct{ dir string }

func (l local) Write(ctx context.Context, key string, data []byte) error {
	return l.WriteStream(ctx, key, bytes.NewReader(data), int64(len(data)))
}
func (l local) WriteStream(ctx context.Context, key string, src io.Reader, size int64) error {
	if err := validateKey(key); err != nil {
		return err
	}
	if err := os.MkdirAll(l.dir, 0700); err != nil {
		return err
	}
	root, err := os.OpenRoot(l.dir)
	if err != nil {
		return err
	}
	defer root.Close()
	if err = root.MkdirAll(filepath.Dir(key), 0700); err != nil {
		return err
	}
	f, err := root.OpenFile(key, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = io.CopyN(f, src, size)
	if err == nil {
		err = ctx.Err()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return errors.Join(err, root.Remove(key))
	}
	return nil
}
func (l local) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	return l.OpenSeekable(ctx, key)
}

func (l local) OpenSeekable(_ context.Context, key string) (io.ReadSeekCloser, error) {
	if err := validateKey(key); err != nil {
		return nil, err
	}
	return os.OpenInRoot(l.dir, key)
}
func (l local) Delete(_ context.Context, key string) error {
	if err := validateKey(key); err != nil {
		return err
	}
	root, err := os.OpenRoot(l.dir)
	if err == nil {
		defer root.Close()
		err = root.Remove(key)
	}
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
