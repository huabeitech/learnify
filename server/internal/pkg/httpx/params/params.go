package params

import (
	"encoding/json"
	"io"

	"learnify/server/internal/pkg/httpx"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

// ReadBody decodes a request body without committing an invalid-parameter response.
func ReadBody(c *gin.Context, dst any) error {
	if c.Request.ContentLength == 0 {
		return nil
	}
	var err error
	switch c.ContentType() {
	case binding.MIMEJSON:
		err = c.ShouldBindJSON(dst)
	case binding.MIMEXML, binding.MIMEXML2:
		err = c.ShouldBindXML(dst)
	default:
		return httpx.NewError(httpx.CodeInvalidParam, "请求参数错误")
	}
	if err != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "请求参数错误")
	}
	return nil
}

// ReadJSON reads a single JSON value from the request body.
func ReadJSON(c *gin.Context, dst any) error {
	return DecodeJSON(json.NewDecoder(c.Request.Body), dst)
}

// DecodeJSON reads a single value using the supplied decoder options.
func DecodeJSON(decoder *json.Decoder, dst any) error {
	if err := decoder.Decode(dst); err != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "请求内容或大小无效")
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return httpx.NewError(httpx.CodeInvalidParam, "请求格式错误")
	}
	return nil
}
