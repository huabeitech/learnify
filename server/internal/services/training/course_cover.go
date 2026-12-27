package training

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
	"io"
	"log/slog"

	"github.com/google/uuid"
	"golang.org/x/image/draw"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/storage"
	"learnify/server/internal/tenant"
)

const courseCoverPath = "/api/v1/org/training/course-covers/"
const MaxCoverBytes = 5 << 20

func prepareCourseCover(data []byte) ([]byte, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || len(data) > MaxCoverBytes || (format != "jpeg" && format != "png") ||
		int64(cfg.Width)*int64(cfg.Height) > 16_000_000 {
		return nil, invalid("请选择 5 MiB 以内、最多 1600 万像素的 JPG 或 PNG 图片")
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, invalid("封面图片损坏")
	}
	// Use the same centered 16:9 crop as the editor and bound list downloads.
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	cropW, cropH := min(w, max(1, h*16/9)), min(h, max(1, w*9/16))
	x, y := (w-cropW)/2, (h-cropH)/2
	crop := image.Rect(x, y, x+cropW, y+cropH).Add(bounds.Min)
	width := min(960, cropW)
	cover := image.NewRGBA(image.Rect(0, 0, width, max(1, width*9/16)))
	draw.Draw(cover, cover.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.ApproxBiLinear.Scale(cover, cover.Bounds(), img, crop, draw.Over, nil)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, cover, &jpeg.Options{Quality: 85}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func courseCoverLocation(v model.CourseContent) *storage.Location {
	if v.CoverObjectKey == "" || v.CoverStorageType == "" {
		return nil
	}
	return &storage.Location{Provider: v.CoverStorageType, ObjectKey: v.CoverObjectKey}
}
func (*trainingService) OpenCourseCover(s *Scope, id string) (io.ReadCloser, error) {
	if uuid.Validate(id) != nil {
		return nil, httpx.NewError(httpx.CodeNotFound, "封面不存在")
	}
	c, d := s.Q.Course, s.Q.CourseDraft
	url := courseCoverPath + id
	row, err := c.Select(c.CoverStorageType, c.CoverObjectKey).Where(c.CoverURL.Eq(url)).First()
	var content model.CourseContent
	if missing(err) {
		draft, err := d.Select(d.CoverStorageType, d.CoverObjectKey).
			Where(d.CoverURL.Eq(url), d.Columns(d.CourseID).In(c.Select(c.ID))).
			First()
		if err != nil {
			return nil, err
		}
		content = draft.CourseContent
	} else if err != nil {
		return nil, err
	} else {
		content = row.CourseContent
	}
	loc := courseCoverLocation(content)
	if loc == nil {
		return nil, httpx.NewError(httpx.CodeNotFound, "封面不存在")
	}
	return loc.Open(s.DB.Statement.Context)
}

func (s *Scope) prepareDraftOverview(
	content *model.CourseContent,
	in dto.CourseDraftInput,
	coverData []byte,
) (*storage.Location, error) {
	content.Title, content.Summary = in.Title, in.Summary
	if in.Introduction != nil {
		content.Introduction = *in.Introduction
	}
	if in.RemoveCover {
		content.CoverURL = ""
		content.CoverStorageType = ""
		content.CoverObjectKey = ""
	}
	if coverData != nil {
		loc, err := storage.Upload(
			s.DB.Statement.Context,
			coverData,
			storage.UploadOptions{
				Purpose:        storage.CourseCover,
				OrganizationID: tenant.ID(s.DB),
				Extension:      "jpg",
			},
		)
		if err != nil {
			return nil, err
		}

		content.CoverURL = courseCoverPath + uuid.NewString()
		content.CoverStorageType = loc.Provider
		content.CoverObjectKey = loc.ObjectKey
		return &loc, nil
	}
	return nil, nil
}

func cleanupCourseCover(ctx context.Context, old, current model.CourseContent) {
	if loc := courseCoverLocation(old); loc != nil && old.CoverObjectKey != current.CoverObjectKey {
		if err := loc.Delete(context.WithoutCancel(ctx)); err != nil {
			slog.Warn("obsolete course cover cleanup failed", "error", err)
		}
	}
}
