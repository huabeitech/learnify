package training

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"path/filepath"
	"strings"

	"learnify/server/internal/model"
	"learnify/server/internal/services/aitask"
	"learnify/server/internal/storage"
	"learnify/shared/agentapi"
)

type Material struct {
	Name string
	Data []byte
}

const maxMaterials = 5

func materialCapabilities(names []string) []string {
	caps := []string{agentapi.CapabilityText}
	for _, n := range names {
		switch strings.ToLower(filepath.Ext(n)) {
		case ".docx":
			caps = append(caps, agentapi.CapabilityDOCX, agentapi.CapabilityPDF)
		case ".pdf":
			caps = append(caps, agentapi.CapabilityPDF)
		}
	}
	return caps
}

func materials(files []Material, names *[]string) (string, error) {
	if len(files) > maxMaterials {
		return "", invalid("每次最多添加五份资料")
	}
	digest := sha256.New()
	for _, f := range files {
		if len(f.Data) == 0 || len(f.Data) > agentapi.MaxInput || len(f.Name) > 240 {
			return "", invalid("文件不能为空，最大 10 MiB，文件名不超过 240 字节")
		}
		switch strings.ToLower(filepath.Ext(f.Name)) {
		case ".png", ".jpg", ".jpeg":
			cfg, format, err := image.DecodeConfig(bytes.NewReader(f.Data))
			if err != nil || (format != "png" && format != "jpeg") ||
				int64(cfg.Width)*int64(cfg.Height) > 32000000 {
				return "", invalid("请使用有效的 PNG 或 JPEG 图片，最多 3200 万像素")
			}
		case ".pdf", ".txt", ".docx":
		default:
			return "", invalid("仅支持 PNG、JPEG、PDF、DOCX、TXT")
		}
		*names = append(*names, f.Name)
		fmt.Fprintf(digest, "%x", sha256.Sum256(f.Data))
	}
	return fmt.Sprintf("%x", digest.Sum(nil)), nil
}

func (s *Service) stageMaterials(files []Material) ([]*model.AIWorkspaceFile, error) {
	var staged []*model.AIWorkspaceFile
	for _, f := range files {
		ext := strings.ToLower(filepath.Ext(f.Name))
		if ext == ".jpeg" {
			ext = ".jpg"
		}
		ref, e := aitask.StageInput(s.DB, storage.AgentWorkspace, "input"+ext, f.Data)
		if e != nil {
			return staged, e
		}
		staged = append(staged, ref)
	}
	return staged, nil
}

func (s *Service) discardMaterial(id uint64) error {
	a := s.Q.Attachment
	file, err := a.Where(a.ID.Eq(id)).First()
	if err != nil {
		return err
	}
	return s.Q.AIWorkspaceFile.Create(&model.AIWorkspaceFile{
		Path:      fmt.Sprintf("discard/input/%d", id),
		Ownership: model.FileOwned, Status: model.FileDeleting, Purpose: model.FileInput, Origin: "{}",
		AttachmentID: file.ID, Provider: file.StorageType, ObjectKey: file.ObjectKey,
	})
}
