package training

import (
	"strconv"

	"learnify/server/internal/pkg/dto"
	"learnify/shared/paperimport"
)

func (*trainingService) ImportMaterials(
	s *Scope,
	ids ...uint64,
) (map[uint64][]dto.PaperMaterial, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	q := s.Q.PaperImportSource
	sources, e := q.Where(q.ImportID.In(ids...)).Order(q.Position).Find()
	if e != nil {
		return nil, e
	}
	result := map[uint64][]dto.PaperMaterial{}
	for _, src := range sources {
		result[src.ImportID] = append(
			result[src.ImportID],
			dto.PaperMaterial{
				Key:    strconv.Itoa(src.Position),
				Name:   src.Name,
				Pasted: src.Name == paperimport.PastedName,
			},
		)
	}
	return result, nil
}
