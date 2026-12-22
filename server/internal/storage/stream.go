package storage

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"time"

	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
)

// Reserve allocates an immutable location. The caller records it before any I/O.
func Reserve(opts UploadOptions) (Location, error) {
	provider, _, err := Default()
	if err != nil {
		return Location{}, err
	}
	key, err := opts.key(time.Now())
	return Location{Provider: provider, ObjectKey: key}, err
}

type streaming interface {
	WriteStream(context.Context, string, io.Reader, int64) error
	Stat(context.Context, string) (int64, error)
}

func (l Location) WriteStream(ctx context.Context, src io.Reader, size int64) error {
	if size <= 0 {
		return errors.New("invalid content length")
	}
	store, e := For(l.Provider)
	if e != nil {
		return e
	}
	if s, ok := store.(streaming); ok {
		return s.WriteStream(ctx, l.ObjectKey, io.LimitReader(src, size), size)
	}
	if size > 10<<20 {
		return errors.New("storage driver requires streaming")
	}
	data, e := io.ReadAll(io.LimitReader(src, size))
	if e != nil {
		return e
	}
	if int64(len(data)) != size {
		return io.ErrUnexpectedEOF
	}
	return store.Write(ctx, l.ObjectKey, data)
}

func (l Location) Stat(ctx context.Context) (int64, error) {
	store, e := For(l.Provider)
	if e != nil {
		return 0, e
	}
	if s, ok := store.(streaming); ok {
		return s.Stat(ctx, l.ObjectKey)
	}
	r, e := l.Open(ctx)
	if e != nil {
		return 0, e
	}
	defer r.Close()
	return io.Copy(io.Discard, r)
}
func (l Location) CopyTo(ctx context.Context, dst Location, limit int64) error {
	size, e := l.Stat(ctx)
	if e != nil {
		return e
	}
	if size > limit {
		return errors.New("copy size exceeds limit")
	}
	r, e := l.Open(ctx)
	if e != nil {
		return e
	}
	defer r.Close()
	return dst.WriteStream(ctx, r, size)
}
func (l local) Stat(ctx context.Context, key string) (int64, error) {
	r, e := l.Open(ctx, key)
	if e != nil {
		return 0, e
	}
	defer r.Close()
	info, e := r.(fs.File).Stat()
	if e != nil {
		return 0, e
	}
	return info.Size(), nil
}
func (s *ossStore) Stat(ctx context.Context, key string) (int64, error) {
	if e := validateKey(key); e != nil {
		return 0, e
	}
	res, e := s.client.HeadObject(
		ctx,
		&oss.HeadObjectRequest{Bucket: oss.Ptr(s.bucket), Key: oss.Ptr(key)},
	)
	if e != nil {
		var se *oss.ServiceError
		if errors.As(e, &se) && se.StatusCode == 404 {
			return 0, errors.Join(fs.ErrNotExist, e)
		}
		return 0, e
	}
	return res.ContentLength, nil
}

func (l Location) OpenSeekable(ctx context.Context) (io.ReadSeekCloser, error) {
	store, err := For(l.Provider)
	if err != nil {
		return nil, err
	}
	return store.OpenSeekable(ctx, l.ObjectKey)
}

// Direct mode opens an OSS range at the seek offset on the first read.
func (s *ossStore) OpenSeekable(ctx context.Context, key string) (io.ReadSeekCloser, error) {
	if err := validateKey(key); err != nil {
		return nil, err
	}
	return s.client.OpenFile(ctx, s.bucket, key)
}
