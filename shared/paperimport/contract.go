package paperimport

import (
	"path/filepath"
	"slices"
	"strings"

	"learnify/shared/agentapi"
)

var Key = agentapi.Key{Kind: "paper_import", Version: 1}

type Input struct {
	Materials        []PaperMaterial `json:"materials"`
	IgnoreUnreadable bool            `json:"ignoreUnreadable"`
}

type Batch struct {
	Progress PaperImportProgress `json:"progress"`
	Blocks   []PaperSourceBlock  `json:"blocks,omitempty"`
	Draft    *PaperImportDraft   `json:"draft,omitempty"`
}

func Requirements(files []File) []string {
	var needs []string
	for _, f := range files {
		capability := "text"
		switch strings.ToLower(filepath.Ext(f.Name)) {
		case ".pdf":
			capability = "pdf"
		case ".docx":
			if _, plain, _ := InspectWord(f.Data); !plain {
				capability = "docx"
			}
		}
		if !slices.Contains(needs, capability) {
			needs = append(needs, capability)
		}
	}
	slices.Sort(needs)
	return needs
}
