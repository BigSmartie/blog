package api

import (
	"Blog-backend/internal/service"
	"Blog-backend/pkg/utils"

	"github.com/gin-gonic/gin"
)

var authService service.AuthService

type LoginReq struct {
	Code string `json:"code" binding:"required"`
}

// GiteeLogin GiteeLogin 前端回调后调用此接口
func GiteeLogin(c *gin.Context) {
	var req LoginReq
	// 绑定 JSON 参数
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, "参数错误: Code不能为空")
		return
	}

	// 调用 Service
	token, user, err := authService.LoginWithGitee(req.Code)
	if err != nil {
		utils.Fail(c, "登录失败: "+err.Error())
		return
	}

	// 返回 Token 和用户信息
	utils.Ok(c, gin.H{
		"token": token,
		"user":  user,
	})
}
