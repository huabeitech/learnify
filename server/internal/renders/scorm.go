package renders

import (
	"encoding/json"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/scorm"
	"learnify/server/internal/repositories"
)

func ScormPackage(row *model.CourseScormPackage, file *model.Attachment) (dto.ScormPackage, error) {
	var manifest scorm.Manifest
	err := json.Unmarshal([]byte(row.Manifest), &manifest)
	return dto.ScormPackage{
		ID: row.ID, CoursewareID: row.CoursewareID, CoursewareRevision: row.CoursewareRevision,
		Name:    file.Name,
		Size:    file.Size,
		Title:   row.Title,
		Version: row.Version,
		Status:  row.Status,
		Error:   row.Error,
		Items:   manifest.Items,
	}, err
}

func coursePackages(
	q *repositories.Query,
	chapters []*model.CourseChapter,
) (map[uint64]*dto.ScormPackage, error) {
	ids := []uint64{}
	for _, ch := range chapters {
		if ch.ScormPackageID != nil {
			ids = append(ids, *ch.ScormPackageID)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	p, a := q.CourseScormPackage, q.Attachment
	packages, err := p.Where(p.ID.In(ids...)).Find()
	if err != nil {
		return nil, err
	}
	files, err := a.Select(a.ID, a.Name, a.Size).
		Where(a.Columns(a.ID).In(p.Select(p.AttachmentID).Where(p.ID.In(ids...)))).
		Find()
	if err != nil {
		return nil, err
	}
	byID := map[uint64]*model.Attachment{}
	for _, f := range files {
		byID[f.ID] = f
	}
	result := map[uint64]*dto.ScormPackage{}
	for _, row := range packages {
		if file := byID[row.AttachmentID]; file != nil {
			pkg, e := ScormPackage(row, file)
			if e != nil {
				return nil, e
			}
			result[row.ID] = &pkg
		}
	}
	return result, nil
}
