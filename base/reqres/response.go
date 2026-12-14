// Package reqres 提供了响应数据的一些功能

package reqres

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ilaziness/gokit/base/errcode"
	"github.com/ilaziness/gokit/log"
)

const successCode = 0
const failCode = 1

// unknownErrMsg 非业务错误码时返回给客户端的模糊提示
const unknownErrMsg = "服务繁忙，请稍后重试"

type Format struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

func Success(ctx *gin.Context, data any) {
	if data == nil {
		data = gin.H{}
	}
	respData := Format{
		Code:    successCode,
		Message: "",
		Data:    data,
	}
	ctx.JSON(http.StatusOK, respData)
}

// Error 向客户端返回错误。业务 errcode 原样返回；
// 其它错误只记日志，客户端只看到模糊提示，避免泄露内部细节。
func Error(ctx *gin.Context, err error) {
	var ec *errcode.Code
	if errors.As(err, &ec) {
		respData := Format{
			Code:    ec.Code,
			Message: ec.Message,
			Data:    ec.Data,
		}
		ctx.JSON(http.StatusOK, respData)
		return
	}
	log.Error(ctx.Request.Context(), "unhandled request error: %v", err)
	respData := Format{
		Code:    failCode,
		Message: unknownErrMsg,
		Data:    gin.H{},
	}
	ctx.JSON(http.StatusOK, respData)
}
