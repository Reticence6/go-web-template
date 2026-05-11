package service

import (
	"web_template/internal/model"
	"web_template/internal/repository/mysql"
	"web_template/pkg/jwt"
	"web_template/pkg/snowflake"
)

// Logic/Service层
// 存放业务逻辑的代码

func SignUp(p *model.ParamSignUp) (err error) {
	// 1. 判断用户存不存在
	if err := mysql.CheckUserExist(p.Username); err != nil {
		return err
	}
	// 2. 生成UID
	userID := snowflake.GenID()
	// 构造一个用户实例
	user := &model.User{
		UserID:   userID,
		Username: p.Username,
		Password: p.Password,
		Status:   1, // 默认正常状态
	}
	// 3. 密码加密
	// 4. 保存到数据库
	return mysql.InsertUser(user)
}

func Login(p *model.ParamLogin) (token string, err error) {
	user := &model.User{
		Username: p.Username,
		Password: p.Password,
	}
	// 传递的是指针，就能拿到userID
	if err := mysql.Login(user); err != nil {
		return "", err
	}
	// 生成JWT token
	return jwt.GenerateToken(user.UserID)

}
