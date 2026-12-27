package training

import (
	"encoding/json"
	"fmt"
	tr "learnify/server/internal/services/training"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"learnify/server/internal/pkg/httpx"
)

// Short streams periodically return through authentication middleware. All
// cursors are database IDs, so a reconnect may land on another server.
func streamActivity(c *gin.Context, id uint64, questions bool) error {
	s := paperImportScope(c)
	task, e := strconv.ParseUint(c.DefaultQuery("task", "0"), 10, 64)
	after, err := strconv.ParseUint(c.DefaultQuery("after", "0"), 10, 64)
	if e != nil || err != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "进度游标无效")
	}
	stream := c.Query("activity") == "stream"
	interrupted := false
	for i := 0; i < 20; i++ {
		feed, err := tr.TrainingService.Activity(s, id, questions, task, after)
		if err != nil {
			if c.Writer.Written() {
				return nil
			}
			return err
		}
		if !stream {
			return httpx.WriteJSON(c, feed)
		}
		if i == 0 {
			c.Header("Content-Type", "text/event-stream")
			c.Header("Cache-Control", "no-cache, no-transform")
			c.Header("X-Accel-Buffering", "no")
		}
		if i == 0 || feed.Interrupted != interrupted || feed.Cursor != after || feed.Task != task ||
			feed.Status != "running" && feed.Status != "queued" {
			b, err := json.Marshal(feed)
			if err != nil {
				return err
			}
			if _, err = fmt.Fprintf(c.Writer, "data: %s\n\n", b); err != nil {
				return nil
			}
			c.Writer.Flush()
		}
		interrupted = feed.Interrupted
		task, after = feed.Task, feed.Cursor
		if feed.More {
			continue
		}
		if feed.Status != "running" && feed.Status != "queued" {
			return nil
		}
		select {
		case <-c.Request.Context().Done():
			return nil
		case <-time.After(750 * time.Millisecond):
		}
	}
	return nil
}
