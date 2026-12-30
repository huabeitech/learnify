package services

import (
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"strings"

	"learnify/server/internal/entitlement"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/repositories"
	"learnify/server/internal/storage"
	"learnify/server/internal/tenant"
)

const WordContentType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"

var AttachmentService = &attachmentService{}

type attachmentService struct{}

// Upload registers the object in the caller's business transaction.
func (*attachmentService) Upload(
	ctx context.Context,
	q *repositories.Query,
	purpose storage.Purpose,
	name string,
	data []byte,
	user string,
) (*model.Attachment, error) {
	if strings.TrimSpace(name) == "" || len(data) == 0 || len(data) > 10<<20 {
		return nil, httpx.NewError(httpx.CodeInvalidParam, "附件名称不能为空，文件大小须在 1 字节到 10 MiB 之间")
	}
	ext := strings.TrimPrefix(filepath.Ext(name), ".")
	contentType := http.DetectContentType(data)
	if purpose == storage.CourseMaterial && strings.EqualFold(ext, "docx") &&
		contentType != "application/pdf" {
		contentType = WordContentType
	} else if purpose == storage.CourseMaterial {
		// The draft multipart endpoint accepts PDFs based on content, regardless of name.
		ext = "pdf"
	}
	location, err := storage.Upload(
		ctx,
		data,
		storage.UploadOptions{
			Purpose:        purpose,
			OrganizationID: tenant.OrganizationID(ctx),
			Extension:      ext,
		},
	)
	if err != nil {
		return nil, err
	}
	a := &model.Attachment{
		Name: name, Size: int64(len(data)), ContentType: contentType,
		StorageType: location.Provider, ObjectKey: location.ObjectKey, CreatedBy: user, UpdatedBy: user,
	}
	tx := q.UnderlyingDB()
	if err = entitlement.CheckStorage(tx, tenant.ID(tx), a.Size); err == nil {
		err = q.Attachment.Create(a)
	}
	if err != nil {
		return nil, errors.Join(err, location.Delete(context.WithoutCancel(ctx)))
	}
	return a, nil
}
