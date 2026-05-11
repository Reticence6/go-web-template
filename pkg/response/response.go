package response

import (
	"github.com/gin-gonic/gin"
)

/*
{
	"code" : 1001, // 程序中的错误码
	"msg": xxx,	   // 提示信息
	"data": {},    // 数据
}
*/

type ResponseData struct {
	Code ResCode     `json:"code"`
	Msg  interface{} `json:"msg"`
	Data interface{} `json:"data"`
}

func Error(c *gin.Context, code ResCode) {
	c.JSON(code.StatusCode(), &ResponseData{
		Code: code,
		Msg:  code.Msg(),
		Data: nil,
	})
}

func ErrorWithMsg(c *gin.Context, code ResCode, msg interface{}) {
	c.JSON(code.StatusCode(), &ResponseData{
		Code: code,
		Msg:  msg,
		Data: nil,
	})
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(CodeSuccess.StatusCode(), &ResponseData{
		Code: CodeSuccess,
		Msg:  CodeSuccess.Msg(),
		Data: data,
	})
}
