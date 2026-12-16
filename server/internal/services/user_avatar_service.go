package services

import (
	"bytes"
	"context"
	"errors"
	"image/png"
	"io"
	"log/slog"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/storage"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const avatarPath = "/api/v1/org/auth/avatar/"

// The portal crops photos before upload. Re-encode the bounded PNG to store only pixels.
func (s *userService) UpdateAvatar(user dto.UserResponse, data []byte) (string, error) {
	format, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || format.Width > 512 || format.Height > 512 {
		return "", httpx.NewError(httpx.CodeInvalidParam, "头像必须为不超过 512 × 512 的 PNG 图片")
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return "", httpx.NewError(httpx.CodeInvalidParam, "头像图片损坏")
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, img); err != nil {
		return "", err
	}
	previous, err := s.avatarUser(user.ID, user.AvatarURL)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", httpx.NewError(httpx.CodeConflict, "头像已变更，请刷新后重试")
	}
	if err != nil {
		return "", err
	}
	ctx := s.db().Statement.Context
	location, err := storage.Upload(
		ctx,
		encoded.Bytes(),
		storage.UploadOptions{Purpose: storage.UserAvatar, Extension: "png"},
	)
	if err != nil {
		return "", err
	}
	url := avatarPath + uuid.NewString()
	q := s.query().User
	result, err := q.Where(q.ID.Eq(user.ID), q.AvatarURL.Eq(user.AvatarURL)).UpdateSimple(
		q.AvatarURL.Value(url),
		q.AvatarStorageType.Value(location.Provider),
		q.AvatarObjectKey.Value(location.ObjectKey),
	)
	if err == nil && result.RowsAffected == 0 {
		err = httpx.NewError(httpx.CodeConflict, "头像已变更，请刷新后重试")
	}
	if err != nil {
		return "", errors.Join(err, location.Delete(context.WithoutCancel(ctx)))
	}
	if old, ok := avatarLocation(previous); ok {
		if err := old.Delete(context.WithoutCancel(ctx)); err != nil {
			slog.Warn("obsolete avatar cleanup failed", "error", err)
		}
	}
	return url, nil
}

func (s *userService) OpenAvatar(user dto.UserResponse, id string) (io.ReadCloser, error) {
	if uuid.Validate(id) != nil {
		return nil, httpx.NewError(httpx.CodeNotFound, "头像不存在")
	}
	url := avatarPath + id
	q := s.query()
	u := q.User
	query := u.Select(u.AvatarURL, u.AvatarStorageType, u.AvatarObjectKey).
		Where(u.AvatarURL.Eq(url))
	if user.AvatarURL == url {
		query = query.Where(u.ID.Eq(user.ID))
	} else {
		if !constant.HasPermission(user.IsOrgAdmin, user.Permissions, "course:manage") || user.OrganizationID == nil {
			return nil, httpx.NewError(httpx.CodeNotFound, "头像不存在")
		}
		e := q.CourseEnrollment
		query = query.Join(e, e.UserID.EqCol(u.ID), e.OrganizationID.EqCol(u.OrganizationID)).
			Where(e.OrganizationID.Eq(*user.OrganizationID))
	}
	current, err := query.First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, httpx.NewError(httpx.CodeNotFound, "头像不存在")
	}
	if err != nil {
		return nil, err
	}
	location, ok := avatarLocation(current)
	if !ok {
		return nil, httpx.NewError(httpx.CodeNotFound, "头像不存在")
	}
	return location.Open(s.db().Statement.Context)
}

func (s *userService) avatarUser(id, url string) (*model.User, error) {
	q := s.query().User
	return q.Select(q.AvatarURL, q.AvatarStorageType, q.AvatarObjectKey).
		Where(q.ID.Eq(id), q.AvatarURL.Eq(url)).First()
}

func avatarLocation(user *model.User) (storage.Location, bool) {
	if user.AvatarStorageType != "" && user.AvatarObjectKey != "" {
		return storage.Location{
			Provider:  user.AvatarStorageType,
			ObjectKey: user.AvatarObjectKey,
		}, true
	}
	return storage.Location{}, false
}
