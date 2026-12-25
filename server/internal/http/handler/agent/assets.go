package agent

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image/png"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"learnify/server/internal/model"
	"learnify/server/internal/services/aitask"
	"learnify/server/internal/services/training"
	"learnify/shared/agentapi"
)

const maxImageDimension = 2048

// Each upload strategy authorizes the task before reading the body and
// derives the storage path from validated content or the current attempt.
type assetPolicy struct {
	accepts func(agentapi.Key) bool
	limit   int64
	path    func([]byte, int) (string, error)
}

var assetPolicies = map[string]assetPolicy{
	agentapi.ImageAsset: {
		accepts: agentapi.Key.IsDocumentSkill,
		limit:   agentapi.MaxAsset,
		path:    imagePath,
	},
	agentapi.PreviewAsset: {
		accepts: func(k agentapi.Key) bool { return k == agentapi.DocumentConvert },
		limit:   agentapi.MaxPreview,
		path:    previewPath,
	},
}

func asset(c *gin.Context, r *aitask.Runtime) (any, error) {
	policy, ok := assetPolicies[c.Param("key")]
	if !ok || !policy.accepts(r.Task.TaskKey()) {
		return nil, aitask.ErrConflict
	}
	data, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, policy.limit))
	if err != nil {
		return nil, aitask.ErrLimit
	}
	path, err := policy.path(data, r.Task.Attempt)
	if err != nil {
		return nil, err
	}
	ref, err := r.Put(c.Request.Context(), path, model.FileAsset, data, nil)
	return agentapi.Receipt{Asset: ref}, err
}

func imagePath(data []byte, _ int) (string, error) {
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width > maxImageDimension || cfg.Height > maxImageDimension {
		return "", aitask.ErrConflict
	}
	if _, err = png.Decode(bytes.NewReader(data)); err != nil {
		return "", aitask.ErrConflict
	}
	return fmt.Sprintf("assets/%x.png", sha256.Sum256(data)), nil
}

func previewPath(data []byte, attempt int) (string, error) {
	if !bytes.HasPrefix(data, []byte("%PDF-")) || !bytes.Contains(data, []byte("%%EOF")) {
		return "", aitask.ErrConflict
	}
	return training.CoursePreviewPath(attempt), nil
}
