package mysql

import (
	"errors"
	"web_template/internal/model"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// DAO层
// 把每一步数据库操作封装成函数
// 等待logic层根据业务需求调用

var (
	ErrorUserExist       = errors.New("用户已存在")
	ErrorUserNotExist    = errors.New("用户不存在")
	ErrorInvalidPassword = errors.New("用户名或密码错误")
)

// CheckUserExist 检查指定用户名的用户是否存在
func CheckUserExist(username string) (err error) {
	var count int64
	err = db.Model(&model.User{}).Where("username = ?", username).Count(&count).Error
	if err != nil {
		return err
	}
	if count > 0 {
		return ErrorUserExist
	}
	return nil
}

// InsertUser 向数据库中插入一条新的用户记录
func InsertUser(user *model.User) (err error) {
	// 对密码进行 bcrypt 加密
	hashedPassword, err := encryptPassword(user.Password)
	if err != nil {
		return err
	}
	user.Password = hashedPassword

	// 执行SQL语句入库 (GORM)
	err = db.Create(user).Error
	return
}

// encryptPassword 使用 bcrypt 对密码进行加密
func encryptPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func Login(user *model.User) (err error) {
	oPassword := user.Password // 用户登录的明文密码

	err = db.Where("username = ?", user.Username).First(user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrorUserNotExist
	}
	if err != nil {
		return err
	}

	// 使用 bcrypt 校验密码
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(oPassword))
	if err != nil {
		return ErrorInvalidPassword
	}

	return nil
}
