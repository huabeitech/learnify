package task

import (
	"fmt"
	"learnify/server/internal/repositories"
	"strings"

	"gorm.io/gorm"
)

func resolvePoints(db *gorm.DB, cell string) ([]uint64, error) {
	if strings.TrimSpace(cell) == "" {
		return nil, nil
	}
	points, e := repositories.Use(db).KnowledgePoint.Find()
	if e != nil {
		return nil, e
	}
	names := map[uint64]string{}
	parents := map[uint64]uint64{}
	for _, p := range points {
		names[p.ID] = p.Name
		if p.ParentID != nil {
			parents[p.ID] = *p.ParentID
		}
	}
	matches := map[string][]uint64{}
	for _, p := range points {
		path := p.Name
		for parent := parents[p.ID]; parent != 0; parent = parents[parent] {
			path = names[parent] + "/" + path
		}
		matches[p.Name] = append(matches[p.Name], p.ID)
		if path != p.Name {
			matches[path] = append(matches[path], p.ID)
		}
	}
	seen := map[uint64]bool{}
	var ids []uint64
	for _, part := range strings.FieldsFunc(cell, func(r rune) bool { return r == ';' || r == '；' || r == '\n' }) {
		name := strings.TrimSpace(part)
		if name == "" {
			continue
		}
		found := matches[name]
		if len(found) == 0 {
			return nil, invalid(fmt.Sprintf("知识点「%s」不存在", name))
		}
		if len(found) > 1 {
			return nil, invalid(fmt.Sprintf("知识点「%s」重名，请填写完整路径", name))
		}
		if !seen[found[0]] {
			ids = append(ids, found[0])
			seen[found[0]] = true
		}
	}
	return ids, nil
}
