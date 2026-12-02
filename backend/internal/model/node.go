package model

import (
	"time"

	"gorm.io/gorm"
)

type Node struct {
	ID       uint   `gorm:"primarykey" json:"id"`
	ParentID uint   `gorm:"index;default:0" json:"parent_id"`
	Sort     int    `gorm:"default:0" json:"sort"`
	Slug     string `gorm:"type:varchar(128);uniqueIndex" json:"slug"`
	Type     int    `gorm:"type:tinyint;default:1" json:"type"`
	Title     string `gorm:"type:varchar(255);not null" json:"title"`
	Summary   string `gorm:"type:varchar(500)" json:"summary"`
	Content   string `gorm:"type:longtext" json:"content,omitempty"`
	Cover     string `gorm:"type:varchar(255)" json:"cover"`
	WordCount int    `gorm:"default:0" json:"word_count"`
	IsPinned  bool   `gorm:"default:false;index" json:"is_pinned"`

	IsCommentable bool `gorm:"default:true" json:"is_commentable"`
	Status        int  `gorm:"type:tinyint;default:1" json:"status"`
	Visibility    int  `gorm:"type:tinyint;default:1" json:"visibility"`
	ViewCount     int  `gorm:"default:0" json:"view_count"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Children []*Node `gorm:"-" json:"children,omitempty"`
}

func (Node) TableName() string {
	return "nodes"
}
