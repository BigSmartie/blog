package core

import (
	"Blog-backend/global"
	"Blog-backend/internal/model"
	"Blog-backend/pkg/utils"
	"fmt"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func InitDB() {
	dsn := global.Config.GetString("database.dsn")
	if dsn == "" {
		panic("数据库连接串(dsn)为空，请检查 config/config.yaml")
	}

	var gormLogger logger.Interface
	if global.Config.GetString("server.mode") == "debug" {
		gormLogger = logger.Default.LogMode(logger.Info)
	} else {
		gormLogger = logger.Default.LogMode(logger.Warn)
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger:      gormLogger,
		PrepareStmt: true,
	})
	if err != nil {
		panic("连接数据库失败: " + err.Error())
	}

	sqlDB, err := db.DB()
	if err != nil {
		panic("获取数据库连接池失败: " + err.Error())
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)
	sqlDB.SetConnMaxIdleTime(30 * time.Minute)

	if err := db.AutoMigrate(
		&model.Node{},
		&model.User{},
		&model.Comment{},
		&model.Link{},
		&model.SiteSetting{},
	); err != nil {
		panic("自动建表失败: " + err.Error())
	}

	global.DB = db
	backfillNodeMetadata(db)
	fmt.Println("数据库连接成功，表结构已同步")
}

// backfillNodeMetadata populates summary and word_count for legacy rows after AutoMigrate.
func backfillNodeMetadata(db *gorm.DB) {
	var legacyNodes []model.Node
	if err := db.Where("content <> '' AND (word_count = 0 OR summary = '')").Find(&legacyNodes).Error; err != nil {
		return
	}
	for _, n := range legacyNodes {
		updates := map[string]any{
			"word_count": utils.CountMarkdownWords(n.Content),
			"summary":    utils.ExtractSummary(n.Content, n.Summary, 140),
		}
		if n.Cover == "" {
			if firstImg := utils.ExtractFirstImage(n.Content); firstImg != "" {
				updates["cover"] = firstImg
			}
		}
		_ = db.Model(&model.Node{}).Where("id = ?", n.ID).Updates(updates).Error
	}
}
