package router

import (
	"Blog-backend/global"
	"Blog-backend/internal/api"
	"Blog-backend/internal/middleware"
	"net/http"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func InitRouter() *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(buildCORS())

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/rss.xml", api.GetRSSFeed)
	r.GET("/sitemap.xml", api.GetSitemap)

	apiGroup := r.Group("/api")
	{
		public := apiGroup.Group("")
		public.Use(middleware.JWTAuthOptional())
		{
			public.GET("/rss.xml", api.GetRSSFeed)
			public.GET("/sitemap.xml", api.GetSitemap)
			public.GET("/nodes/tree", api.GetTree)
			public.GET("/node/:slug", api.GetNodeDetail)
			public.GET("/nodes/search", api.SearchNodes)
			public.GET("/nodes/recent", api.GetRecentNodes)
			public.GET("/comments", api.GetComments)
			public.GET("/links", api.GetLinks)
			public.GET("/music/qq", api.GetQQPlaylist)
			public.GET("/music/qq/url", api.GetQQSongURL)
			public.GET("/background-settings", api.GetBackgroundSettings)
			public.POST("/auth/gitee", api.GiteeLogin)
		}

		auth := apiGroup.Group("")
		auth.Use(middleware.JWTAuth())
		{
			auth.POST("/comment", api.CreateComment)
		}

		admin := apiGroup.Group("/admin")
		admin.Use(middleware.JWTAuth(), middleware.AdminRequired())
		{
			admin.POST("/node", api.UpsertNode)
			admin.DELETE("/node/:id", api.DeleteNode)
			admin.POST("/import", api.ImportNode)
			admin.POST("/upload", api.UploadImage)
			admin.DELETE("/comment/:id", api.DeleteComment)
			admin.POST("/link", api.CreateLink)
			admin.DELETE("/link/:id", api.DeleteLink)
			admin.PUT("/background-settings", api.UpdateBackgroundSettings)
			admin.GET("/music/auth", api.GetQQMusicAuthStatus)
			admin.PUT("/music/auth", api.UpdateQQMusicAuth)
			admin.POST("/music/refresh", api.RefreshQQMusicAuth)
			admin.DELETE("/music/auth", api.ClearQQMusicAuth)
			admin.POST("/notify/test", api.TestNotify)
		}
	}

	return r
}

func buildCORS() gin.HandlerFunc {
	frontendOrigin := strings.TrimSpace(global.Config.GetString("server.frontend_origin"))
	allowedOrigins := []string{
		frontendOrigin,
		"http://localhost:5173",
		"http://127.0.0.1:5173",
		"https://bigsmartie.cn",
		"https://blog.fenghao.xyz",
	}

	return cors.New(cors.Config{
		AllowOriginFunc: func(origin string) bool {
			if origin == "" {
				return true
			}

			for _, item := range allowedOrigins {
				if item != "" && origin == item {
					return true
				}
			}

			return strings.HasPrefix(origin, "http://localhost:") ||
				strings.HasPrefix(origin, "http://127.0.0.1:") ||
				strings.HasPrefix(origin, "https://localhost:")
		},
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{"Origin", "Content-Length", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	})
}
