package training

import (
	"reflect"
	"testing"

	"learnify/server/internal/pkg/dto"
)

func TestMergeDraftItems(t *testing.T) {
	a := dto.PaperImportItem{
		Key:           "a",
		Points:        1,
		Label:         "1",
		Sources:       []int{5},
		AnswerSources: []int{9},
	}
	b := dto.PaperImportItem{Key: "b", Points: 2}
	old := []dto.PaperImportItem{a, b}
	edit := dto.PaperImportItem{Key: "a", Points: 2, Sources: []int{8}}
	excluded := b
	excluded.Excluded = true
	want := a
	want.Points, want.Modified = 2, true
	for _, order := range [][]string{nil, {"b", "a"}} {
		items, err := mergeDraftItems(old, []dto.PaperImportItem{excluded, edit}, order)
		if err != nil || !reflect.DeepEqual(items[1], want) || !items[0].Excluded ||
			!items[0].Modified {
			t.Fatalf("unexpected edit or source change: %+v, %v", items, err)
		}
	}

	unknown := dto.PaperImportItem{Key: "new"}
	other := b
	other.Points++
	if items, err := mergeDraftItems(old, []dto.PaperImportItem{edit, other}, nil); err != nil ||
		items[0].Points != 2 ||
		items[1].Points != 3 {
		t.Fatal(items, err)
	}
	for _, test := range []struct {
		name    string
		changes []dto.PaperImportItem
		order   []string
	}{
		{"replace key", []dto.PaperImportItem{unknown, b}, nil},
		{"unknown patch", []dto.PaperImportItem{unknown}, []string{"a", "b"}},
		{"duplicate patch", []dto.PaperImportItem{edit, edit}, []string{"a", "b"}},
		{"duplicate position", nil, []string{"b", "b"}},
		{"remove", []dto.PaperImportItem{a}, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := mergeDraftItems(old, test.changes, test.order); err == nil {
				t.Fatal("unexpected draft accepted")
			}
		})
	}
}

func TestOnlyInvalidKeptItemsBlockImport(t *testing.T) {
	d := dto.PaperImportDraft{
		Items: []dto.PaperImportItem{
			{Points: 2},
			{Points: 3, Problem: "invalid"},
			{Excluded: true, Problem: "excluded"},
		},
	}
	if count, n, total := importTotals(d); count != 2 || n != 1 || total != 5 {
		t.Fatal(count, n, total)
	}
}

func TestExplicitOnePointReplacesImportDefault(t *testing.T) {
	old := []dto.PaperImportItem{{Key: "a", Points: 1, DefaultPoints: true}}
	changed := []dto.PaperImportItem{{Key: "a", Points: 1}}
	items, err := mergeDraftItems(old, changed, nil)
	if err != nil || items[0].DefaultPoints || !items[0].Modified {
		t.Fatal(items, err)
	}
}
