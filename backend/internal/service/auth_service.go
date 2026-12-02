package service

import (
	"Blog-backend/global"
	"Blog-backend/internal/model"
	"Blog-backend/pkg/utils"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"gorm.io/gorm"
)

type AuthService struct{}

type GiteeTokenResp struct {
	AccessToken string `json:"access_token"`
	Error       string `json:"error"`
}

type GiteeUserResp struct {
	ID        int    `json:"id"`
	Login     string `json:"login"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
	Email     string `json:"email"`
}

func (s *AuthService) LoginWithGitee(code string) (string, *model.User, error) {
	clientID := global.Config.GetString("gitee.client_id")
	clientSecret := global.Config.GetString("gitee.client_secret")
	redirectURI := global.Config.GetString("gitee.redirect_uri")
	adminID := global.Config.GetInt("gitee.admin_gitee_id")
	if clientID == "" || clientSecret == "" || redirectURI == "" {
		return "", nil, errors.New("gitee 配置不完整")
	}

	client := &http.Client{Timeout: 10 * time.Second}

	tokenResp, err := client.PostForm("https://gitee.com/oauth/token", url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"client_id":     {clientID},
		"client_secret": {clientSecret},
		"redirect_uri":  {redirectURI},
	})
	if err != nil {
		return "", nil, err
	}
	defer tokenResp.Body.Close()

	if tokenResp.StatusCode >= http.StatusBadRequest {
		body, _ := io.ReadAll(io.LimitReader(tokenResp.Body, 2048))
		return "", nil, fmt.Errorf("获取授权令牌失败: %s", strings.TrimSpace(string(body)))
	}

	var tokenData GiteeTokenResp
	if err := json.NewDecoder(tokenResp.Body).Decode(&tokenData); err != nil {
		return "", nil, err
	}
	if tokenData.AccessToken == "" {
		if tokenData.Error != "" {
			return "", nil, fmt.Errorf("获取授权令牌失败: %s", tokenData.Error)
		}
		return "", nil, errors.New("gitee 未返回 access_token")
	}

	userReq, err := http.NewRequest(http.MethodGet, "https://gitee.com/api/v5/user?access_token="+url.QueryEscape(tokenData.AccessToken), nil)
	if err != nil {
		return "", nil, err
	}

	userResp, err := client.Do(userReq)
	if err != nil {
		return "", nil, err
	}
	defer userResp.Body.Close()

	if userResp.StatusCode >= http.StatusBadRequest {
		body, _ := io.ReadAll(io.LimitReader(userResp.Body, 2048))
		return "", nil, fmt.Errorf("获取用户信息失败: %s", strings.TrimSpace(string(body)))
	}

	var gtUser GiteeUserResp
	if err := json.NewDecoder(userResp.Body).Decode(&gtUser); err != nil {
		return "", nil, err
	}
	if gtUser.ID == 0 {
		return "", nil, errors.New("gitee 用户信息不完整")
	}

	var user model.User
	err = global.DB.Where("gitee_id = ?", gtUser.ID).First(&user).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil, err
	}

	role := 2
	if gtUser.ID == adminID {
		role = 1
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		user = model.User{
			GiteeID: gtUser.ID,
		}
	}

	user.Username = gtUser.Login
	user.Nickname = gtUser.Name
	if user.Nickname == "" {
		user.Nickname = gtUser.Login
	}
	user.Avatar = gtUser.AvatarURL
	user.Email = gtUser.Email
	user.Role = role
	user.LastLogin = time.Now()

	if err := global.DB.Save(&user).Error; err != nil {
		return "", nil, err
	}

	token, err := utils.GenerateToken(user.ID, user.Role)
	return token, &user, err
}
