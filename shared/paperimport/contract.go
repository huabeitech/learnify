package paperimport

import (
	"path/filepath"
	"slices"
	"strings"

	"learnify/shared/agentapi"
	"learnify/shared/document"
)

const Skill = "paper-import"

var Key = agentapi.DocumentSkill(Skill)

type Batch = agentapi.DocumentBatch[PaperImportDraft]

func Requirements(files []File) []string {
	var needs []string
	for _, f := range files {
		capability := agentapi.CapabilityText
		switch strings.ToLower(filepath.Ext(f.Name)) {
		case ".pdf":
			capability = agentapi.CapabilityPDF
		case ".docx":
			if _, plain, _ := document.InspectWord(f.Data); !plain {
				capability = agentapi.CapabilityDOCX
			}
		}
		if !slices.Contains(needs, capability) {
			needs = append(needs, capability)
		}
	}
	slices.Sort(needs)
	return needs
}
