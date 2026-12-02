package global

import (
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

var (
	Config *viper.Viper // 全局配置对象
	DB     *gorm.DB     // 全局数据库连接对象
)
