package service

import (
	"errors"
	"web_template/internal/model"
	"web_template/internal/repository/mysql"
	"web_template/pkg/jwt"
	"web_template/pkg/snowflake"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Logic/Service层
// 存放业务逻辑的代码

var (
	ErrUserExist       = errors.New("用户已存在")
	ErrUserNotExist    = errors.New("用户不存在")
	ErrInvalidPassword = errors.New("用户名或密码错误")
)

// encryptPassword 使用 bcrypt 对密码进行加密
func encryptPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func SignUp(p *model.ParamSignUp) error {
	// 1. 判断用户存不存在
	exist, err := mysql.CheckUserExist(p.Username)
	if err != nil {
		return err
	}
	if exist {
		return ErrUserExist
	}

	// 2. 生成UID
	userID := snowflake.GenID()

	// 3. 密码加密
	hashedPassword, err := encryptPassword(p.Password)
	if err != nil {
		return err
	}

	// 构造一个用户实例
	user := &model.User{
		UserID:   userID,
		Username: p.Username,
		Password: hashedPassword,
		Status:   1, // 默认正常状态
	}

	// 4. 保存到数据库
	return mysql.InsertUser(user)
}

func Login(p *model.ParamLogin) (string, error) {
	// 1. 获取用户
	user, err := mysql.GetUserByUsername(p.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", ErrUserNotExist
		}
		return "", err
	}

	// 2. 校验密码
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(p.Password))
	if err != nil {
		return "", ErrInvalidPassword
	}

	// 3. 生成JWT token
	return jwt.GenerateToken(user.UserID)
}
