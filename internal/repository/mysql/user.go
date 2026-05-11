package mysql

import (
	"web_template/internal/model"
)

// DAO层
// 把每一步数据库操作封装成函数，等待service层根据业务需求调用

// CheckUserExist 检查指定用户名的用户是否存在
func CheckUserExist(username string) (bool, error) {
	var count int64
	err := db.Model(&model.User{}).Where("username = ?", username).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// InsertUser 向数据库中插入一条新的用户记录
func InsertUser(user *model.User) error {
	// 执行SQL语句入库 (GORM)
	return db.Create(user).Error
}

// GetUserByUsername 根据用户名获取用户信息
func GetUserByUsername(username string) (*model.User, error) {
	var user model.User
	err := db.Where("username = ?", username).First(&user).Error
	return &user, err
}
