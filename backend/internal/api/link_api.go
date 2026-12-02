package api

import (
	"Blog-backend/global"
	"Blog-backend/internal/model"
	"Blog-backend/pkg/utils"

	"github.com/gin-gonic/gin"
)

// GetLinks 获取友链列表
func GetLinks(c *gin.Context) {
	var links []model.Link
	// 按 Sort 字段正序排列
	global.DB.Order("sort asc").Find(&links)
	utils.Ok(c, links)
}

// CreateLink 添加或更新友链 (Admin)
func CreateLink(c *gin.Context) {
	var link model.Link
	if err := c.ShouldBindJSON(&link); err != nil {
		utils.Fail(c, "参数错误")
		return
	}
	if link.ID > 0 {
		if err := global.DB.Save(&link).Error; err != nil {
			utils.Fail(c, "更新失败")
			return
		}
		utils.Ok(c, link)
		return
	}
	if err := global.DB.Create(&link).Error; err != nil {
		utils.Fail(c, "添加失败")
		return
	}
	utils.Ok(c, link)
}

// DeleteLink 删除友链 (Admin)
func DeleteLink(c *gin.Context) {
	id := c.Param("id")
	if err := global.DB.Delete(&model.Link{}, id).Error; err != nil {
		utils.Fail(c, "删除失败")
		return
	}
	utils.Ok(c, "删除成功")
}
