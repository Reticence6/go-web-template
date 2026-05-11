package model

import (
	"time"

	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID         int64          `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserID     int64          `gorm:"column:user_id;uniqueIndex" json:"user_id"`
	Username   string         `gorm:"column:username;uniqueIndex;type:varchar(64);not null" json:"username"`
	Password   string         `gorm:"column:password;type:varchar(255);not null" json:"-"`
	Email      *string        `gorm:"column:email;uniqueIndex;type:varchar(128)" json:"email"`
	Phone      *string        `gorm:"column:phone;uniqueIndex;type:varchar(32)" json:"phone"`
	Avatar     *string        `gorm:"column:avatar;type:varchar(255)" json:"avatar"`
	Status     int8           `gorm:"column:status;type:tinyint;not null;default:1" json:"status"`
	CreateTime time.Time      `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdateTime time.Time      `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`
}
