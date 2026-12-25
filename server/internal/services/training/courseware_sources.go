package training

import (
	"fmt"

	"learnify/server/internal/model"
)

type CoursewareSource struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}

func (s *Service) coursewareSources(id uint64) ([]CoursewareSource, error) {
	a := s.Q.CoursewareAsset
	assets, e := a.Where(a.CoursewareID.Eq(id)).Order(a.ID).Find()
	if e != nil {
		return nil, e
	}
	var sources []CoursewareSource
	for _, ref := range assets {
		f := s.Q.Attachment
		file, e := f.Where(f.ID.Eq(ref.AttachmentID)).First()
		if e != nil {
			return nil, e
		}
		sources = append(
			sources,
			CoursewareSource{ID: ref.ID, Name: file.Name},
		)
	}
	return sources, nil
}

// Return removed private inputs to the staged-file cleaner after commit.
func (s *Service) discardCoursewareSources(id uint64) error {
	a := s.Q.CoursewareAsset
	query := a.Where(a.CoursewareID.Eq(id))
	assets, e := query.Find()
	if e != nil {
		return e
	}
	for _, asset := range assets {
		f := s.Q.Attachment
		file, e := f.Where(f.ID.Eq(asset.AttachmentID)).First()
		if e != nil {
			return e
		}
		discard := model.AIWorkspaceFile{
			Path:         fmt.Sprintf("discard/courseware/%d", asset.ID),
			Ownership:    model.FileOwned,
			Status:       model.FileDeleting,
			Purpose:      model.FileInput,
			Origin:       "{}",
			AttachmentID: file.ID,
			Provider:     file.StorageType,
			ObjectKey:    file.ObjectKey,
		}
		if e = s.Q.AIWorkspaceFile.Create(&discard); e != nil {
			return e
		}
	}
	_, e = query.Delete()
	return e
}
