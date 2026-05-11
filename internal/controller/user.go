package controller

import (
	"errors"

	"web_template/internal/model"
	"web_template/internal/repository/mysql"
	"web_template/internal/service"
	"web_template/pkg/response"
	myvalidator "web_template/pkg/validator"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

// SignUpHandler 处理注册请求的函数
func SignUpHandler(c *gin.Context) {

	// 1. 获取参数和参数校验
	p := new(model.ParamSignUp)
	if err := c.ShouldBindJSON(p); err != nil {
		// 请求参数有误，直接返回响应
		zap.L().Error("SignUp with invalid param", zap.Error(err))
		// 判断err是不是validator.ValidationErrors类型
		errs, ok := err.(validator.ValidationErrors)
		if !ok {
			response.Error(c, response.CodeInvalidParam)
			return
		}
		response.ErrorWithMsg(c, response.CodeInvalidParam, myvalidator.RemoveTopStruct(errs.Translate(myvalidator.Trans)))
		return
	}
	// 对请求参数进行详细的业务规则校验
	/*if len(p.Username) == 0 || len(p.Password) == 0 || len(p.RePassword) == 0 || p.RePassword != p.Password {
		zap.L().Error("SignUp with invalid param")
		c.JSON(http.StatusOK, gin.H{
			"msg": "请求参数有误",
		})
		return
	}*/

	//fmt.Println(p)
	// 2. 业务处理
	if err := service.SignUp(p); err != nil {
		if errors.Is(err, mysql.ErrorUserExist) {
			response.Error(c, response.CodeUserExist)
			return
		}
		response.Error(c, response.CodeServerBusy)
		return
	}
	// 3. 返回响应
	response.Success(c, nil)
}

// LoginHandler 处理登录请求的函数
func LoginHandler(c *gin.Context) {
	// 1.获取请求参数及参数校验
	p := new(model.ParamLogin)
	if err := c.ShouldBindJSON(p); err != nil {
		// 请求参数有误，直接返回响应
		zap.L().Error("Login with invalid param", zap.Error(err))
		// 判断err是不是validator.ValidationErrors类型
		errs, ok := err.(validator.ValidationErrors)
		if !ok {
			response.Error(c, response.CodeInvalidParam)
			return
		}
		//c.JSON(http.StatusOK, gin.H{
		//	"msg": removeTopStruct(errs.Translate(trans)), // 翻译错误
		//})
		response.ErrorWithMsg(c, response.CodeInvalidParam, myvalidator.RemoveTopStruct(errs.Translate(myvalidator.Trans)))
		return
	}
	// 2.业务逻辑处理
	token, err := service.Login(p)
	if err != nil {
		zap.L().Error("service.Login failed", zap.String("username", p.Username), zap.Error(err))
		if errors.Is(err, mysql.ErrorUserNotExist) {
			response.Error(c, response.CodeUserNotExist)
			return
		}
		response.Error(c, response.CodeInvalidPassword)
		return
	}
	// 3.返回响应
	/*c.JSON(http.StatusOK, gin.H{
		"msg": "登录成功",
	})*/
	response.Success(c, token)
}
