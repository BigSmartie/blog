package api

import (
	"Blog-backend/internal/model"
	"Blog-backend/internal/service"
	"Blog-backend/pkg/utils"
	"fmt"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

var nodeService service.NodeService

func GetTree(c *gin.Context) {
	tree, err := nodeService.GetNodeTree(!isAdminRequest(c))
	if err != nil {
		utils.Fail(c, "获取数据失败: "+err.Error())
		return
	}

	utils.Ok(c, tree)
}

func GetNodeDetail(c *gin.Context) {
	slug := strings.TrimSpace(c.Param("slug"))
	if slug == "" {
		utils.Fail(c, "参数错误")
		return
	}

	cacheKey := fmt.Sprintf("view:%s:%s", c.ClientIP(), slug)
	node, err := nodeService.GetNodeDetail(slug, !isAdminRequest(c), cacheKey)
	if err != nil {
		utils.FailWithCode(c, 404, "文章不存在或无权查看")
		return
	}

	utils.Ok(c, node)
}

func SearchNodes(c *gin.Context) {
	keyword := strings.TrimSpace(c.Query("keyword"))
	if keyword == "" {
		utils.Ok(c, []model.Node{})
		return
	}

	nodes, err := nodeService.SearchNodes(keyword, !isAdminRequest(c))
	if err != nil {
		utils.Fail(c, "搜索失败")
		return
	}

	utils.Ok(c, nodes)
}

func GetRecentNodes(c *gin.Context) {
	limit := 10
	if rawLimit := strings.TrimSpace(c.Query("limit")); rawLimit != "" {
		if parsed, err := strconv.Atoi(rawLimit); err == nil {
			limit = parsed
		}
	}

	nodes, err := nodeService.GetRecentNodes(limit)
	if err != nil {
		utils.Fail(c, "获取最近文章失败")
		return
	}

	utils.Ok(c, nodes)
}

func isAdminRequest(c *gin.Context) bool {
	role, exists := c.Get("role")
	if !exists {
		return false
	}

	roleValue, ok := role.(int)
	return ok && roleValue == 1
}
