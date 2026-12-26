package training

import (
	"fmt"
	"slices"

	"learnify/server/internal/model"
)

type CoursewareSource struct {
	ID           uint64 `json:"id"`
	Name         string `json:"name"`
	AttachmentID uint64 `json:"-"`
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
			CoursewareSource{ID: ref.ID, Name: file.Name, AttachmentID: file.ID},
		)
	}
	return sources, nil
}

// Return removed private inputs to the staged-file cleaner after commit.
func (s *Service) discardCoursewareSources(id uint64, keep []uint64) error {
	a := s.Q.CoursewareAsset
	query := a.Where(a.CoursewareID.Eq(id))
	if len(keep) > 0 {
		query = query.Where(a.ID.NotIn(keep...))
	}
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
		if e = s.Q.AIWorkspaceFile.Create(&model.AIWorkspaceFile{Path: fmt.Sprintf("discard/courseware/%d", asset.ID), Ownership: model.FileOwned, Status: model.FileDeleting, Purpose: model.FileInput, Origin: "{}", AttachmentID: file.ID, Provider: file.StorageType, ObjectKey: file.ObjectKey}); e != nil {
			return e
		}
	}
	_, e = query.Delete()
	return e
}

func (s *Service) retainedSources(
	id uint64,
	keep []uint64,
) ([]CoursewareSource, *model.Courseware, error) {
	if id == 0 {
		return nil, nil, nil
	}
	row, e := s.ownedCourseware(id, false)
	if e != nil {
		return nil, nil, e
	}
	if row.Revision != 0 || (row.Status != "failed" && row.Status != "cancelled") {
		return nil, nil, conflict("生成状态已变化，请刷新后重试")
	}
	q := s.Q.CoursewareTurn
	n, e := q.Where(q.CoursewareID.Eq(id)).Count()
	if e != nil {
		return nil, nil, e
	}
	if n > 0 {
		return nil, nil, conflict("请在原对话中继续")
	}
	sources, e := s.coursewareSources(id)
	if e != nil {
		return nil, nil, e
	}
	sources = slices.DeleteFunc(
		sources,
		func(source CoursewareSource) bool { return !slices.Contains(keep, source.ID) },
	)
	if len(sources) != len(keep) {
		return nil, nil, invalid("参考资料已变化，请刷新后再试")
	}
	return sources, row, nil
}
