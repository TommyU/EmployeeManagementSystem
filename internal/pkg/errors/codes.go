package errors

import "fmt"

const (
	CodeSuccess       = 0
	CodeAIError       = 1
	CodeDBError       = 2
	CodeCacheError    = 3
	CodeNoPayroll     = 101
	CodeLeaveBalance  = 102
	CodeNoPayslip     = 103
	CodeSecurePass    = 104
	CodeForbidden     = 105
	CodeInvalidParam  = 106
)

type BizError struct {
	Code    int
	Message string
}

func (e *BizError) Error() string {
	return fmt.Sprintf("biz error %d: %s", e.Code, e.Message)
}

func New(code int, message string) *BizError {
	return &BizError{Code: code, Message: message}
}

func InvalidParam(msg string) *BizError {
	return New(CodeInvalidParam, msg)
}

func Forbidden() *BizError {
	return New(CodeForbidden, "无权限")
}
