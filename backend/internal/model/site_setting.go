package model

import "time"

// SiteSetting stores global, administrator-managed presentation settings.
type SiteSetting struct {
	ID         uint      `gorm:"primarykey" json:"id"`
	SettingKey string    `gorm:"type:varchar(64);uniqueIndex;not null" json:"setting_key"`
	Value      string    `gorm:"type:longtext;not null" json:"value"`
	UpdatedAt  time.Time `json:"updated_at"`
}
