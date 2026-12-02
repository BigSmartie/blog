package core

import (
	"Blog-backend/global"
	"fmt"

	"github.com/spf13/viper"
)

// InitConfig 读取配置文件
func InitConfig() {
	// 实例化 Viper
	v := viper.New()

	// 设置配置文件路径
	v.SetConfigFile("config/config.yaml")
	v.SetConfigType("yaml")

	// 读取文件
	if err := v.ReadInConfig(); err != nil {
		panic(fmt.Errorf("读取配置文件失败: %s", err))
	}

	// 赋值给全局变量
	global.Config = v
	fmt.Println("配置加载成功！")
}
