package model

import "time"

// Link 友链表
type Link struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	Name      string    `gorm:"type:varchar(64)" json:"name"`
	URL       string    `gorm:"type:varchar(255)" json:"url"`
	Avatar    string    `gorm:"type:varchar(255)" json:"avatar"`
	Desc      string    `gorm:"type:varchar(255)" json:"desc"`
	Sort      int       `gorm:"default:0" json:"sort"`
	CreatedAt time.Time `json:"-"`
}
