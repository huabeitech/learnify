package httpx

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// GetPathUint64 parses a named path parameter as an unsigned decimal integer.
func GetPathUint64(c *gin.Context, name string) (uint64, error) {
	return strconv.ParseUint(c.Param(name), 10, 64)
}

// GetPathUUID reads a named path parameter as a canonical UUID.
func GetPathUUID(c *gin.Context, name string) (string, error) {
	return ParseUUID(c.Param(name))
}

// ParseUUID returns the canonical form of a non-zero UUID.
func ParseUUID(value string) (string, error) {
	parsed, err := uuid.Parse(value)
	if err != nil || parsed == uuid.Nil {
		return "", NewError(CodeInvalidParam, "UUID 参数无效")
	}
	return parsed.String(), nil
}
