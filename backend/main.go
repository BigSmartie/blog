package main

import (
	"Blog-backend/core"
	"Blog-backend/global"
	"Blog-backend/internal/api"
	"Blog-backend/internal/router"
	"Blog-backend/pkg/utils"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	uploadBackup := flag.String("upload-backup", "", "upload a local backup file to COS backups/db/ and exit")
	notifyAlert := flag.String("notify-alert", "", "send an alert message via configured SMTP/Webhook and exit")
	notifySubject := flag.String("notify-subject", "BigSmartie Blog 站点巡检告警", "subject for -notify-alert")
	flag.Parse()

	core.InitConfig()

	if path := strings.TrimSpace(*uploadBackup); path != "" {
		objectKey := "backups/db/" + filepath.Base(path)
		cosURL, err := utils.UploadFileToCOS(path, objectKey)
		if err != nil {
			log.Fatalf("上传备份至 COS 失败: %v", err)
		}
		fmt.Println(cosURL)
		return
	}

	if msg := strings.TrimSpace(*notifyAlert); msg != "" {
		if err := utils.SendNotification(strings.TrimSpace(*notifySubject), msg); err != nil {
			log.Fatalf("发送通知失败: %v", err)
		}
		fmt.Println("notify ok")
		return
	}

	applyGinMode(global.Config.GetString("server.mode"))
	core.InitDB()
	api.StartQQMusicKeeper()

	r := router.InitRouter()

	port := strings.TrimSpace(global.Config.GetString("server.port"))
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("博客后端已启动，监听端口: %s", port)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func applyGinMode(mode string) {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case gin.ReleaseMode:
		gin.SetMode(gin.ReleaseMode)
	case gin.TestMode:
		gin.SetMode(gin.TestMode)
	default:
		gin.SetMode(gin.DebugMode)
	}
}
