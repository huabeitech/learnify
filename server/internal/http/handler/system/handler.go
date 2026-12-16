package system

import (
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/sqls"

	"github.com/gin-gonic/gin"
)

func Health(c *gin.Context) error {
	dbStatus := "not_configured"
	if db := sqls.DB(); db != nil {
		sqlDB, err := db.DB()
		if err != nil {
			dbStatus = "error"
		} else if err := sqlDB.PingContext(c.Request.Context()); err != nil {
			dbStatus = "unhealthy"
		} else {
			dbStatus = "healthy"
		}
	}

	return httpx.WriteJSON(c, map[string]string{
		"status":   "ok",
		"database": dbStatus,
	})
}
