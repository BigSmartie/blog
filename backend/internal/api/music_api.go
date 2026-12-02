package api

import (
	"Blog-backend/global"
	"Blog-backend/internal/model"
	"Blog-backend/pkg/utils"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const qqMusicAuthSettingKey = "qq_music_auth"

type QQMusicAuthConfig struct {
	Cookie     string `json:"cookie"`
	PlaylistID string `json:"playlist_id"`
}

type QQTrack struct {
	Mid      string `json:"mid"`
	Title    string `json:"title"`
	Artist   string `json:"artist"`
	Album    string `json:"album"`
	Cover    string `json:"cover"`
	PlayURL  string `json:"play_url"`
	QQLink   string `json:"qq_link"`
	IsVIP    bool   `json:"is_vip"`
	Duration int    `json:"duration"`
}

type QQPlaylistPayload struct {
	PlaylistID   string    `json:"playlist_id"`
	PlaylistName string    `json:"playlist_name"`
	VIPActive    bool      `json:"vip_active"`
	VIPExpired   bool      `json:"vip_expired"`
	Tracks       []QQTrack `json:"tracks"`
	Source       string    `json:"source"`
}

type cachedPlaylist struct {
	Data      QQPlaylistPayload
	ExpiresAt time.Time
}

var (
	qqMusicCache sync.Map
	qqHTTP       = &http.Client{Timeout: 8 * time.Second}
	reCookieUin  = regexp.MustCompile(`(?:^|;\s*)(?:wxuin|uin|p_uin|o_uin)=o?0*(\d+)`)
)

func loadQQMusicAuth() QQMusicAuthConfig {
	var cfg QQMusicAuthConfig
	var record model.SiteSetting
	if err := global.DB.Where("setting_key = ?", qqMusicAuthSettingKey).First(&record).Error; err == nil {
		_ = json.Unmarshal([]byte(record.Value), &cfg)
	}
	if strings.TrimSpace(cfg.Cookie) == "" {
		cfg.Cookie = strings.TrimSpace(global.Config.GetString("music.qq_cookie"))
	}
	if strings.TrimSpace(cfg.PlaylistID) == "" {
		cfg.PlaylistID = strings.TrimSpace(global.Config.GetString("music.qq_playlist_id"))
	}
	return cfg
}

func extractUinFromCookie(cookie string) string {
	m := reCookieUin.FindStringSubmatch(cookie)
	if len(m) >= 2 {
		return m[1]
	}
	return "0"
}

// GetQQMusicAuthStatus returns masked VIP status for Admin UI.
func GetQQMusicAuthStatus(c *gin.Context) {
	cfg := loadQQMusicAuth()
	uin := extractUinFromCookie(cfg.Cookie)
	utils.Ok(c, gin.H{
		"configured":  strings.TrimSpace(cfg.Cookie) != "",
		"uin":         uin,
		"playlist_id": cfg.PlaylistID,
	})
}

// UpdateQQMusicAuth allows Admin to save their own QQ Music VIP Cookie & default playlist.
func UpdateQQMusicAuth(c *gin.Context) {
	var req QQMusicAuthConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, "参数格式错误")
		return
	}

	existing := loadQQMusicAuth()
	if strings.TrimSpace(req.Cookie) != "" {
		existing.Cookie = strings.TrimSpace(req.Cookie)
	}
	if strings.TrimSpace(req.PlaylistID) != "" {
		existing.PlaylistID = strings.TrimSpace(req.PlaylistID)
	}

	payload, err := json.Marshal(existing)
	if err != nil {
		utils.Fail(c, "序列化配置失败")
		return
	}

	record := model.SiteSetting{SettingKey: qqMusicAuthSettingKey}
	if err := global.DB.Where("setting_key = ?", qqMusicAuthSettingKey).
		Assign(model.SiteSetting{Value: string(payload)}).
		FirstOrCreate(&record).Error; err != nil {
		utils.Fail(c, "保存 QQ 音乐配置失败")
		return
	}

	// Clear playlist cache so VIP vkeys are re-fetched immediately
	qqMusicCache.Range(func(key, _ any) bool {
		qqMusicCache.Delete(key)
		return true
	})

	utils.Ok(c, gin.H{
		"configured":  strings.TrimSpace(existing.Cookie) != "",
		"uin":         extractUinFromCookie(existing.Cookie),
		"playlist_id": existing.PlaylistID,
	})
}

// ClearQQMusicAuth removes saved VIP cookie (Admin).
func ClearQQMusicAuth(c *gin.Context) {
	_ = global.DB.Where("setting_key = ?", qqMusicAuthSettingKey).Delete(&model.SiteSetting{}).Error
	qqMusicCache.Range(func(key, _ any) bool {
		qqMusicCache.Delete(key)
		return true
	})
	utils.Ok(c, "已清除 QQ 音乐登录凭证")
}

// GetQQPlaylist fetches public QQ Music playlist metadata and playable vkeys.
func GetQQPlaylist(c *gin.Context) {
	authCfg := loadQQMusicAuth()
	playlistID := strings.TrimSpace(c.Query("id"))
	if playlistID == "" {
		playlistID = authCfg.PlaylistID
	}
	if playlistID == "" {
		playlistID = "8882329596"
	}

	if cached, ok := qqMusicCache.Load(playlistID); ok {
		entry := cached.(cachedPlaylist)
		if time.Now().Before(entry.ExpiresAt) {
			utils.Ok(c, entry.Data)
			return
		}
	}

	payload, err := fetchQQPlaylistFromUpstream(playlistID, authCfg.Cookie)
	if err != nil {
		utils.Ok(c, QQPlaylistPayload{
			PlaylistID:   playlistID,
			PlaylistName: "QQ 音乐歌单（离线兜底）",
			VIPActive:    strings.TrimSpace(authCfg.Cookie) != "",
			Tracks:       []QQTrack{},
			Source:       "fallback",
		})
		return
	}

	qqMusicCache.Store(playlistID, cachedPlaylist{
		Data:      payload,
		ExpiresAt: time.Now().Add(20 * time.Minute),
	})
	utils.Ok(c, payload)
}

func fetchQQPlaylistFromUpstream(playlistID, cookie string) (QQPlaylistPayload, error) {
	endpoint := "https://c.y.qq.com/qzone/fcg-bin/fcg_ucc_getcdinfo_byids_cp.fcg?" + url.Values{
		"type":        {"1"},
		"json":        {"1"},
		"utf8":        {"1"},
		"onlysong":    {"0"},
		"new_format":  {"1"},
		"disstid":     {playlistID},
		"format":      {"json"},
		"platform":    {"yqq.json"},
		"hostUin":     {"0"},
		"needNewCode": {"0"},
	}.Encode()

	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return QQPlaylistPayload{}, err
	}
	req.Header.Set("Referer", "https://y.qq.com/portal/playlist.html")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}

	resp, err := qqHTTP.Do(req)
	if err != nil {
		return QQPlaylistPayload{}, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return QQPlaylistPayload{}, err
	}

	var parsed struct {
		Code   int `json:"code"`
		Cdlist []struct {
			Dissname string `json:"dissname"`
			Songlist []struct {
				Mid      string `json:"mid"`
				Name     string `json:"name"`
				Interval int    `json:"interval"`
				Pay      struct {
					PayPlay int `json:"pay_play"`
				} `json:"pay"`
				Singer []struct {
					Name string `json:"name"`
				} `json:"singer"`
				Album struct {
					Name string `json:"name"`
					Mid  string `json:"mid"`
				} `json:"album"`
			} `json:"songlist"`
		} `json:"cdlist"`
	}

	if err := json.Unmarshal(raw, &parsed); err != nil || len(parsed.Cdlist) == 0 {
		return QQPlaylistPayload{}, fmt.Errorf("invalid qq playlist response")
	}

	cd := parsed.Cdlist[0]
	totalSongs := len(cd.Songlist)
	tracks := make([]QQTrack, 0, totalSongs)
	initialMids := make([]string, 0, 50)
	for _, s := range cd.Songlist {
		if s.Mid == "" {
			continue
		}
		singers := make([]string, 0, len(s.Singer))
		for _, sg := range s.Singer {
			if sg.Name != "" {
				singers = append(singers, sg.Name)
			}
		}
		cover := ""
		if s.Album.Mid != "" {
			cover = fmt.Sprintf("https://y.gtimg.cn/music/photo_new/T002R300x300M000%s.jpg", s.Album.Mid)
		}
		tracks = append(tracks, QQTrack{
			Mid:      s.Mid,
			Title:    s.Name,
			Artist:   strings.Join(singers, " / "),
			Album:    s.Album.Name,
			Cover:    cover,
			QQLink:   fmt.Sprintf("https://y.qq.com/n/ryqq/songDetail/%s", s.Mid),
			IsVIP:    s.Pay.PayPlay == 1,
			Duration: s.Interval,
		})
		if len(initialMids) < 50 {
			initialMids = append(initialMids, s.Mid)
		}
	}

	sip, vkeyMap := fetchQQVkeys(initialMids, cookie)
	if sip == "" {
		sip = "https://isure.stream.qqmusic.qq.com/"
	}
	vipTrackCount := 0
	vipResolvedCount := 0
	for i := range tracks {
		if i < 50 && tracks[i].IsVIP {
			vipTrackCount++
		}
		if purl, ok := vkeyMap[tracks[i].Mid]; ok && purl != "" {
			tracks[i].PlayURL = sip + purl
			if i < 50 && tracks[i].IsVIP {
				vipResolvedCount++
			}
		}
	}

	vipExpired := cookie != "" && vipTrackCount > 0 && vipResolvedCount == 0

	return QQPlaylistPayload{
		PlaylistID:   playlistID,
		PlaylistName: cd.Dissname,
		VIPActive:    cookie != "",
		VIPExpired:   vipExpired,
		Tracks:       tracks,
		Source:       "qq_music",
	}, nil
}

// GetQQSongURL resolves a fresh playable URL on demand for any songmid in large playlists.
func GetQQSongURL(c *gin.Context) {
	mid := strings.TrimSpace(c.Query("mid"))
	if mid == "" {
		utils.Fail(c, "缺少歌曲 mid")
		return
	}
	authCfg := loadQQMusicAuth()
	sip, vkeyMap := fetchQQVkeys([]string{mid}, authCfg.Cookie)
	if sip == "" {
		sip = "https://isure.stream.qqmusic.qq.com/"
	}
	playURL := ""
	if purl := vkeyMap[mid]; purl != "" {
		playURL = sip + purl
	}
	utils.Ok(c, gin.H{
		"mid":      mid,
		"play_url": playURL,
	})
}

// parseCookieMap parses a Cookie header string into key-value pairs.
func parseCookieMap(raw string) map[string]string {
	m := make(map[string]string)
	for _, part := range strings.Split(raw, ";") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) == 2 && kv[0] != "" {
			m[kv[0]] = kv[1]
		}
	}
	return m
}

func upsertCookieValue(raw, key, val string) string {
	parts := strings.Split(raw, ";")
	updated := false
	out := make([]string, 0, len(parts)+1)
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed == "" {
			continue
		}
		kv := strings.SplitN(trimmed, "=", 2)
		if len(kv) == 2 && kv[0] == key {
			out = append(out, key+"="+val)
			updated = true
		} else {
			out = append(out, trimmed)
		}
	}
	if !updated {
		out = append(out, key+"="+val)
	}
	return strings.Join(out, "; ")
}

// TryRefreshQQCookie attempts to renew qm_keyst / qqmusic_key using wxrefresh_token or active session.
func TryRefreshQQCookie() (bool, string) {
	cfg := loadQQMusicAuth()
	if strings.TrimSpace(cfg.Cookie) == "" {
		return false, "未配置 Cookie"
	}

	cm := parseCookieMap(cfg.Cookie)
	refreshToken := cm["wxrefresh_token"]
	openID := cm["wxopenid"]
	uin := extractUinFromCookie(cfg.Cookie)
	musickey := cm["qm_keyst"]
	if musickey == "" {
		musickey = cm["qqmusic_key"]
	}

	loginParam := map[string]any{
		"code":          "",
		"openid":        openID,
		"refresh_token": refreshToken,
		"str_musicid":   uin,
		"musickey":      musickey,
		"loginMode":     2,
	}
	if refreshToken == "" {
		loginParam["loginMode"] = 1
	}

	reqBody := map[string]any{
		"comm": map[string]any{
			"uin":    uin,
			"format": "json",
			"ct":     24,
			"cv":     0,
		},
		"req_0": map[string]any{
			"module": "music.login.LoginServer",
			"method": "Login",
			"param":  loginParam,
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return false, err.Error()
	}

	req, err := http.NewRequest(http.MethodPost, "https://u.y.qq.com/cgi-bin/musicu.fcg", bytes.NewReader(bodyBytes))
	if err != nil {
		return false, err.Error()
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Referer", "https://y.qq.com/")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Cookie", cfg.Cookie)

	resp, err := qqHTTP.Do(req)
	if err != nil {
		return false, err.Error()
	}
	defer resp.Body.Close()

	newCookie := cfg.Cookie
	changed := false

	// 1. Capture any Set-Cookie updates from QQ Music response
	for _, sc := range resp.Cookies() {
		if (sc.Name == "qm_keyst" || sc.Name == "qqmusic_key" || sc.Name == "wxrefresh_token") && sc.Value != "" {
			if cm[sc.Name] != sc.Value {
				newCookie = upsertCookieValue(newCookie, sc.Name, sc.Value)
				changed = true
			}
		}
	}

	// 2. Also inspect JSON payload for refreshed musickey / refresh_token
	var refreshResp struct {
		Req0 struct {
			Code int `json:"code"`
			Data struct {
				Musickey     string `json:"musickey"`
				RefreshToken string `json:"refresh_token"`
			} `json:"data"`
		} `json:"req_0"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 256*1024)).Decode(&refreshResp); err == nil {
		if refreshResp.Req0.Data.Musickey != "" && refreshResp.Req0.Data.Musickey != musickey {
			newCookie = upsertCookieValue(newCookie, "qm_keyst", refreshResp.Req0.Data.Musickey)
			newCookie = upsertCookieValue(newCookie, "qqmusic_key", refreshResp.Req0.Data.Musickey)
			changed = true
		}
		if refreshResp.Req0.Data.RefreshToken != "" && refreshResp.Req0.Data.RefreshToken != refreshToken {
			newCookie = upsertCookieValue(newCookie, "wxrefresh_token", refreshResp.Req0.Data.RefreshToken)
			changed = true
		}
	}

	if changed {
		cfg.Cookie = newCookie
		if payload, err := json.Marshal(cfg); err == nil {
			record := model.SiteSetting{SettingKey: qqMusicAuthSettingKey}
			_ = global.DB.Where("setting_key = ?", qqMusicAuthSettingKey).
				Assign(model.SiteSetting{Value: string(payload)}).
				FirstOrCreate(&record).Error
		}
		qqMusicCache.Range(func(key, _ any) bool {
			qqMusicCache.Delete(key)
			return true
		})
		return true, "Cookie 已自动续期"
	}

	return false, "当前凭证未返回新密钥（可能仍有效或需重新扫码）"
}

// RefreshQQMusicAuth lets Admin manually trigger a cookie renewal attempt.
func RefreshQQMusicAuth(c *gin.Context) {
	renewed, msg := TryRefreshQQCookie()
	utils.Ok(c, gin.H{
		"renewed": renewed,
		"message": msg,
	})
}

// StartQQMusicKeeper runs a background ticker every 12h to renew QQ Music VIP cookies.
func StartQQMusicKeeper() {
	go func() {
		vipAlertSent := false
		checkAndRefresh := func() {
			refreshed, msg := TryRefreshQQCookie()
			if refreshed {
				vipAlertSent = false
				return
			}
			if !vipAlertSent && (strings.Contains(msg, "失败") || strings.Contains(msg, "过期")) {
				vipAlertSent = true
				utils.SendNotificationAsync(
					"QQ 音乐 VIP Cookie 续期异常",
					fmt.Sprintf("自动刷新 QQ 音乐 Cookie 状态：%s\n如需恢复 VIP 曲目播放，请登录 %s 后台更新 Cookie。", msg, siteBaseURL()),
				)
			}
		}

		time.Sleep(30 * time.Second)
		checkAndRefresh()

		ticker := time.NewTicker(12 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			checkAndRefresh()
		}
	}()
}

func fetchQQVkeys(mids []string, cookie string) (string, map[string]string) {
	result := make(map[string]string, len(mids))
	if len(mids) == 0 {
		return "", result
	}

	uin := extractUinFromCookie(cookie)
	songTypes := make([]int, len(mids))
	reqBody := map[string]any{
		"comm": map[string]any{
			"uin":    uin,
			"format": "json",
			"ct":     24,
			"cv":     0,
		},
		"req_0": map[string]any{
			"module": "vkey.GetVkeyServer",
			"method": "CgiGetVkey",
			"param": map[string]any{
				"guid":      "10000",
				"songmid":   mids,
				"songtype":  songTypes,
				"uin":       uin,
				"loginflag": 1,
				"platform":  "20",
			},
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", result
	}

	req, err := http.NewRequest(http.MethodPost, "https://u.y.qq.com/cgi-bin/musicu.fcg", bytes.NewReader(bodyBytes))
	if err != nil {
		return "", result
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Referer", "https://y.qq.com/")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}

	resp, err := qqHTTP.Do(req)
	if err != nil {
		return "", result
	}
	defer resp.Body.Close()

	var vkeyResp struct {
		Req0 struct {
			Data struct {
				Sip        []string `json:"sip"`
				Midurlinfo []struct {
					Songmid string `json:"songmid"`
					Purl    string `json:"purl"`
				} `json:"midurlinfo"`
			} `json:"data"`
		} `json:"req_0"`
	}

	if err := json.NewDecoder(io.LimitReader(resp.Body, 512*1024)).Decode(&vkeyResp); err != nil {
		return "", result
	}

	sip := ""
	for _, s := range vkeyResp.Req0.Data.Sip {
		if strings.HasPrefix(s, "https://") {
			sip = s
			break
		}
	}
	if sip == "" && len(vkeyResp.Req0.Data.Sip) > 0 {
		sip = strings.Replace(vkeyResp.Req0.Data.Sip[0], "http://", "https://", 1)
	}

	for _, info := range vkeyResp.Req0.Data.Midurlinfo {
		if info.Songmid != "" && info.Purl != "" {
			result[info.Songmid] = info.Purl
		}
	}
	return sip, result
}
