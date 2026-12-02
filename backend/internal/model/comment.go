package model

import "time"

// Comment 评论表
type Comment struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	NodeID    uint      `gorm:"index;not null" json:"node_id"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	ParentID  uint      `gorm:"index;default:0" json:"parent_id"`
	Content   string    `gorm:"type:text" json:"content"`
	UserAgent string    `gorm:"type:varchar(255)" json:"-"`
	IP        string    `gorm:"type:varchar(64)" json:"-"`
	IsBlocked bool      `gorm:"default:false" json:"is_blocked"`
	CreatedAt time.Time `json:"created_at"`

	// 关联加载
	User     User       `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Children []*Comment `gorm:"-" json:"children,omitempty"`
}
