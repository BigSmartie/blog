package api

import (
	"Blog-backend/global"
	"Blog-backend/internal/model"
	"Blog-backend/pkg/utils"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetComments(c *gin.Context) {
	nodeID, err := strconv.ParseUint(strings.TrimSpace(c.Query("node_id")), 10, 64)
	if err != nil || nodeID == 0 {
		utils.Ok(c, []model.Comment{})
		return
	}

	var comments []model.Comment
	err = global.DB.
		Preload("User").
		Where("node_id = ? AND is_blocked = ?", nodeID, false).
		Order("created_at asc, id asc").
		Find(&comments).Error
	if err != nil {
		utils.Fail(c, "获取评论失败")
		return
	}

	utils.Ok(c, comments)
}

func CreateComment(c *gin.Context) {
	var req struct {
		NodeID   uint   `json:"node_id"`
		ParentID uint   `json:"parent_id"`
		Content  string `json:"content" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, "参数错误: 内容不能为空")
		return
	}

	content := strings.TrimSpace(req.Content)
	if content == "" {
		utils.Fail(c, "评论内容不能为空")
		return
	}
	if len([]rune(content)) > 2000 {
		utils.Fail(c, "评论内容不能超过 2000 字")
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		utils.FailWithCode(c, 401, "用户未登录")
		return
	}

	var node model.Node
	if err := global.DB.Select("id", "title", "slug", "is_commentable", "status", "visibility").First(&node, req.NodeID).Error; err != nil {
		utils.FailWithCode(c, 404, "文章不存在")
		return
	}
	if !node.IsCommentable {
		utils.Fail(c, "当前文章未开启评论")
		return
	}
	if !isAdminRequest(c) && (node.Status != 2 || node.Visibility != 1) {
		utils.FailWithCode(c, 403, "当前文章不允许评论")
		return
	}

	if req.ParentID != 0 {
		var parent model.Comment
		if err := global.DB.Select("id", "node_id").First(&parent, req.ParentID).Error; err != nil {
			utils.Fail(c, "回复目标不存在")
			return
		}
		if parent.NodeID != req.NodeID {
			utils.Fail(c, "回复目标与当前文章不匹配")
			return
		}
	}

	comment := model.Comment{
		NodeID:    req.NodeID,
		ParentID:  req.ParentID,
		UserID:    userID.(uint),
		Content:   content,
		UserAgent: c.Request.UserAgent(),
		IP:        c.ClientIP(),
	}

	if err := global.DB.Create(&comment).Error; err != nil {
		utils.Fail(c, "评论失败")
		return
	}

	if !isAdminRequest(c) {
		var commenter model.User
		_ = global.DB.Select("nickname", "username").First(&commenter, userID.(uint)).Error
		author := strings.TrimSpace(commenter.Nickname)
		if author == "" {
			author = strings.TrimSpace(commenter.Username)
		}
		if author == "" {
			author = fmt.Sprintf("用户 #%d", userID.(uint))
		}
		postURL := fmt.Sprintf("%s/post/%s", siteBaseURL(), node.Slug)
		subject := fmt.Sprintf("新评论：《%s》", node.Title)
		body := fmt.Sprintf("评论人：%s\n文章：%s\n链接：%s\n内容：\n%s", author, node.Title, postURL, content)
		utils.SendNotificationAsync(subject, body)
	}

	utils.Ok(c, "评论成功")
}

func DeleteComment(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		utils.Fail(c, "评论 ID 格式错误")
		return
	}

	err = global.DB.Transaction(func(tx *gorm.DB) error {
		return deleteRecursive(tx, uint(id))
	})
	if err != nil {
		utils.Fail(c, "删除失败")
		return
	}

	utils.Ok(c, "删除成功")
}

func deleteRecursive(tx *gorm.DB, rootID uint) error {
	var target model.Comment
	if err := tx.Select("id").First(&target, rootID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}

	queue := []uint{rootID}
	ids := make([]uint, 0, 8)

	for len(queue) > 0 {
		currentID := queue[0]
		queue = queue[1:]
		ids = append(ids, currentID)

		var children []uint
		if err := tx.Model(&model.Comment{}).Where("parent_id = ?", currentID).Pluck("id", &children).Error; err != nil {
			return err
		}
		queue = append(queue, children...)
	}

	return tx.Where("id IN ?", ids).Delete(&model.Comment{}).Error
}
