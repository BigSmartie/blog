package api

import (
	"Blog-backend/pkg/utils"

	"github.com/gin-gonic/gin"
)

func UploadImage(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		utils.Fail(c, "未接收到图片")
		return
	}

	// 调用封装好的 OSS 工具类
	url, err := utils.UploadToOSS(file)
	if err != nil {
		utils.Fail(c, "上传腾讯云失败: "+err.Error())
		return
	}

	// 返回云端地址
	utils.Ok(c, gin.H{
		"url": url,
	})
}
