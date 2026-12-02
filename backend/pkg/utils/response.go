package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

func Result(c *gin.Context, code int, msg string, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code: code,
		Msg:  msg,
		Data: data,
	})
}

func Ok(c *gin.Context, data interface{}) {
	Result(c, 200, "success", data)
}

func Fail(c *gin.Context, msg string) {
	Result(c, 400, msg, nil)
}

func FailWithCode(c *gin.Context, code int, msg string) {
	Result(c, code, msg, nil)
}
