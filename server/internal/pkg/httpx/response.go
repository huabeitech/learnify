package httpx

import (
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/render"
)

type Body struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

func WriteJSON(c *gin.Context, result any) error {
	return WriteHTTPStatusJSON(c, http.StatusOK, result)
}

func WriteHTTPStatusJSON(c *gin.Context, status int, result any) error {
	body := buildResponse(result)
	if body.Code != CodeOK {
		status = HTTPStatus(body.Code)
	}
	c.Status(status)
	return render.WriteJSON(c.Writer, body)
}

// Abort stops the middleware chain and writes an API error if the response is still open.
func Abort(c *gin.Context, err *CodeError) {
	c.Abort()
	if !c.Writer.Written() {
		_ = WriteJSON(c, err)
	}
}

// WriteData writes an already prepared response body with its media type.
func WriteData(c *gin.Context, status int, contentType string, data []byte) error {
	c.Status(status)
	resp := render.Data{ContentType: contentType, Data: data}
	return resp.Render(c.Writer)
}

// Stream copies a binary response while preserving write errors for the caller.
func Stream(c *gin.Context, status int, contentType string, source io.Reader) error {
	c.Header("Content-Type", contentType)
	c.Status(status)
	_, err := io.Copy(c.Writer, source)
	return err
}

func buildResponse(result any) Body {
	switch value := result.(type) {
	case nil:
		return success(nil)
	case Body:
		return value
	case *Body:
		if value == nil {
			return success(nil)
		}
		return *value
	case CodeError:
		return failure(&value)
	case *CodeError:
		return failure(value)
	case error:
		if codeError, ok := errors.AsType[*CodeError](value); ok {
			return failure(codeError)
		}
		return failure(NewError(CodeInternal, "服务暂时不可用"))
	default:
		return success(result)
	}
}

func HTTPStatus(code int) int {
	if code == CodeOK {
		return 200
	}
	status := code / 100
	if status >= 400 && status <= 599 {
		return status
	}
	return 500
}

func success(data any) Body { return Body{Code: CodeOK, Message: "ok", Data: data} }

func failure(err *CodeError) Body {
	if err == nil {
		return success(nil)
	}
	return Body{Code: err.Code, Message: err.Message, Data: err.Data}
}
