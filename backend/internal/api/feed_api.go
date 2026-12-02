package api

import (
	"Blog-backend/global"
	"Blog-backend/internal/model"
	"Blog-backend/pkg/utils"
	"encoding/xml"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const defaultSiteBaseURL = "https://bigsmartie.cn"

func siteBaseURL() string {
	if global.Config != nil {
		if origin := strings.TrimSpace(global.Config.GetString("server.frontend_origin")); origin != "" {
			return strings.TrimRight(origin, "/")
		}
	}
	return defaultSiteBaseURL
}

type rssDocument struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	AtomNS  string     `xml:"xmlns:atom,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssAtomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
	Type string `xml:"type,attr"`
}

type rssChannel struct {
	Title         string      `xml:"title"`
	Link          string      `xml:"link"`
	Description   string      `xml:"description"`
	Language      string      `xml:"language"`
	LastBuildDate string      `xml:"lastBuildDate"`
	AtomLink      rssAtomLink `xml:"atom:link"`
	Items         []rssItem   `xml:"item"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	PubDate     string `xml:"pubDate"`
	Description string `xml:"description"`
}

type sitemapURLSet struct {
	XMLName xml.Name     `xml:"urlset"`
	Xmlns   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

type sitemapURL struct {
	Loc        string `xml:"loc"`
	LastMod    string `xml:"lastmod,omitempty"`
	ChangeFreq string `xml:"changefreq,omitempty"`
	Priority   string `xml:"priority,omitempty"`
}

// GetRSSFeed generates a live RSS 2.0 feed of the latest 30 published public posts.
func GetRSSFeed(c *gin.Context) {
	base := siteBaseURL()

	var nodes []model.Node
	err := global.DB.
		Select("id", "slug", "title", "summary", "content", "created_at", "updated_at").
		Where("type = 1 AND status = 2 AND visibility = 1 AND slug NOT IN ?", []string{"home", "friends", "about"}).
		Order("created_at desc, id desc").
		Limit(30).
		Find(&nodes).Error
	if err != nil {
		c.String(http.StatusInternalServerError, "failed to generate rss")
		return
	}

	items := make([]rssItem, 0, len(nodes))
	lastBuild := time.Now()
	for idx, n := range nodes {
		if idx == 0 && !n.UpdatedAt.IsZero() {
			lastBuild = n.UpdatedAt
		}
		link := fmt.Sprintf("%s/post/%s", base, n.Slug)
		desc := utils.ExtractSummary(n.Summary, n.Content, 180)
		pubTime := n.CreatedAt
		if pubTime.IsZero() {
			pubTime = n.UpdatedAt
		}
		items = append(items, rssItem{
			Title:       n.Title,
			Link:        link,
			GUID:        link,
			PubDate:     pubTime.Format(time.RFC1123Z),
			Description: desc,
		})
	}

	doc := rssDocument{
		Version: "2.0",
		AtomNS:  "http://www.w3.org/2005/Atom",
		Channel: rssChannel{
			Title:         "BigSmartie Blog",
			Link:          base + "/",
			Description:   "BigSmartie 的个人博客 — 技术笔记、海岸漫游与生活随笔",
			Language:      "zh-CN",
			LastBuildDate: lastBuild.Format(time.RFC1123Z),
			AtomLink: rssAtomLink{
				Href: base + "/rss.xml",
				Rel:  "self",
				Type: "application/rss+xml",
			},
			Items: items,
		},
	}

	out, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		c.String(http.StatusInternalServerError, "failed to marshal rss")
		return
	}

	c.Header("Cache-Control", "public, max-age=600")
	c.Data(http.StatusOK, "application/rss+xml; charset=utf-8", append([]byte(xml.Header), out...))
}

// GetSitemap generates a live XML sitemap for search engines.
func GetSitemap(c *gin.Context) {
	base := siteBaseURL()
	today := time.Now().Format("2006-01-02")

	var nodes []model.Node
	err := global.DB.
		Select("slug", "updated_at", "created_at").
		Where("type = 1 AND status = 2 AND visibility = 1 AND slug NOT IN ?", []string{"home", "friends", "about"}).
		Order("updated_at desc, id desc").
		Find(&nodes).Error
	if err != nil {
		c.String(http.StatusInternalServerError, "failed to generate sitemap")
		return
	}

	urls := []sitemapURL{
		{Loc: base + "/", LastMod: today, ChangeFreq: "daily", Priority: "1.0"},
		{Loc: base + "/posts", LastMod: today, ChangeFreq: "daily", Priority: "0.9"},
		{Loc: base + "/categories", LastMod: today, ChangeFreq: "weekly", Priority: "0.7"},
		{Loc: base + "/archives", LastMod: today, ChangeFreq: "weekly", Priority: "0.7"},
		{Loc: base + "/friends", LastMod: today, ChangeFreq: "monthly", Priority: "0.6"},
		{Loc: base + "/about", LastMod: today, ChangeFreq: "monthly", Priority: "0.6"},
	}

	for _, n := range nodes {
		if strings.TrimSpace(n.Slug) == "" {
			continue
		}
		t := n.UpdatedAt
		if t.IsZero() {
			t = n.CreatedAt
		}
		urls = append(urls, sitemapURL{
			Loc:        fmt.Sprintf("%s/post/%s", base, n.Slug),
			LastMod:    t.Format("2006-01-02"),
			ChangeFreq: "weekly",
			Priority:   "0.8",
		})
	}

	doc := sitemapURLSet{
		Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9",
		URLs:  urls,
	}

	out, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		c.String(http.StatusInternalServerError, "failed to marshal sitemap")
		return
	}

	c.Header("Cache-Control", "public, max-age=600")
	c.Data(http.StatusOK, "application/xml; charset=utf-8", append([]byte(xml.Header), out...))
}

// TestNotify allows the admin to verify SMTP / Webhook notification delivery.
func TestNotify(c *gin.Context) {
	if !utils.NotifyConfigured() {
		utils.Fail(c, "尚未在 config.yaml 中配置 notify.smtp_* 或 notify.webhook_url")
		return
	}

	subject := "BigSmartie Blog 通知测试"
	body := fmt.Sprintf("这是一条来自 %s 的测试通知。\n时间：%s", siteBaseURL(), time.Now().Format("2006-01-02 15:04:05"))
	if err := utils.SendNotification(subject, body); err != nil {
		utils.Fail(c, "发送测试通知失败: "+err.Error())
		return
	}
	utils.Ok(c, gin.H{"message": "测试通知已发送"})
}
