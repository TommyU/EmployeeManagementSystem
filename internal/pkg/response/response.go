package response

import (
	"net/http"

	bizerr "employmanagement/ems/internal/pkg/errors"

	"github.com/gin-gonic/gin"
)

type Body struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Body{Code: 0, Message: "success", Data: data})
}

func Fail(c *gin.Context, httpStatus int, code int, message string) {
	c.JSON(httpStatus, Body{Code: code, Message: message, Data: nil})
}

func BizFail(c *gin.Context, err *bizerr.BizError) {
	status := http.StatusOK
	if err.Code == bizerr.CodeInvalidParam {
		status = http.StatusBadRequest
	}
	c.JSON(status, Body{Code: err.Code, Message: err.Message, Data: nil})
}

func InternalError(c *gin.Context) {
	c.JSON(http.StatusInternalServerError, Body{
		Code: bizerr.CodeDBError, Message: "internal server error", Data: nil,
	})
}
