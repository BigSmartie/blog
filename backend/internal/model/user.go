package model

import "time"

// User 用户表
type User struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	GiteeID   int       `gorm:"uniqueIndex;not null" json:"gitee_id"`
	Username  string    `gorm:"type:varchar(64)" json:"username"`
	Nickname  string    `gorm:"type:varchar(64)" json:"nickname"`
	Avatar    string    `gorm:"type:varchar(255)" json:"avatar"`
	Email     string    `gorm:"type:varchar(128)" json:"-"`
	Role      int       `gorm:"type:tinyint;default:2" json:"role"`
	LastLogin time.Time `json:"last_login"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"-"`
}
