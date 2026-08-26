package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// 错误码定义
const (
	SuccessCode       = 0
	ErrorCode         = 1000
	InvalidParamsCode = 1001
	UnauthorizedCode  = 1002
	ForbiddenCode     = 1003
	TokenExpiredCode  = 1004
	TokenInvalidCode  = 1005
)

// 成功响应
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    SuccessCode,
		Message: "success",
		Data:    data,
	})
}

// 失败响应
func Error(c *gin.Context, code int, message string) {
	c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: message,
	})
}

// 自定义响应
func JSON(c *gin.Context, code int, data interface{}) {
	c.JSON(code, data)
}
