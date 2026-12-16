package httpx

import "strconv"

const (
	CodeOK               = 0
	CodeInvalidParam     = 40000
	CodeUnauthorized     = 40100
	CodeForbidden        = 40300
	CodeNotFound         = 40400
	CodeMethodNotAllowed = 40500
	CodeConflict         = 40900
	CodeRequestTooLarge  = 41300
	CodeTooManyRequests  = 42900
	CodeInternal         = 50000
)

type CodeError struct {
	Code    int
	Message string
	Data    any
}

func NewError(
	code int,
	message string,
) *CodeError {
	return &CodeError{Code: code, Message: message}
}

func NewErrorData(code int, message string, data any) *CodeError {
	return &CodeError{Code: code, Message: message, Data: data}
}

func (e *CodeError) Error() string { return strconv.Itoa(e.Code) + ": " + e.Message }
