package api

import (
	"Blog-backend/global"
	"Blog-backend/internal/model"
	"Blog-backend/pkg/utils"
	"archive/zip"
	"bytes"
	"io"
	"mime/multipart"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type NodeReq struct {
	ID            uint   `json:"id"`
	ParentID      uint   `json:"parent_id"`
	Slug          string `json:"slug"`
	Title         string `json:"title" binding:"required"`
	Summary       string `json:"summary"`
	Content       string `json:"content"`
	Cover         string `json:"cover"`
	Type          int    `json:"type"`
	Status        int    `json:"status"`
	Visibility    int    `json:"visibility"`
	IsCommentable bool   `json:"is_commentable"`
	IsPinned      bool   `json:"is_pinned"`
	Sort          int    `json:"sort"`
}

func UpsertNode(c *gin.Context) {
	var req NodeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, "参数错误: "+err.Error())
		return
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		utils.Fail(c, "标题不能为空")
		return
	}

	if req.Type != 2 {
		req.Type = 1
	}
	if req.Status != 1 && req.Status != 2 {
		req.Status = 2
	}
	if req.Visibility != 1 && req.Visibility != 2 {
		req.Visibility = 1
	}
	if req.ID > 0 && req.ParentID == req.ID {
		utils.Fail(c, "不能将自己设为父节点")
		return
	}

	if req.ParentID > 0 {
		var parent model.Node
		if err := global.DB.Select("id", "type").First(&parent, req.ParentID).Error; err != nil {
			utils.Fail(c, "父节点不存在")
			return
		}
		if parent.Type != 2 {
			utils.Fail(c, "父节点必须是分类")
			return
		}
	}

	slugBase := req.Slug
	if strings.TrimSpace(slugBase) == "" {
		slugBase = title
	}

	slug, err := utils.EnsureUniqueNodeSlug(global.DB, slugBase, req.ID)
	if err != nil {
		utils.Fail(c, "生成文章别名失败")
		return
	}

	var node model.Node
	if req.ID > 0 {
		if err := global.DB.First(&node, req.ID).Error; err != nil {
			utils.FailWithCode(c, 404, "文章不存在")
			return
		}
	}

	node.ParentID = req.ParentID
	node.Slug = slug
	node.Title = title
	node.Summary = utils.ExtractSummary(req.Content, req.Summary, 140)
	node.Content = req.Content
	node.Cover = strings.TrimSpace(req.Cover)
	node.WordCount = utils.CountMarkdownWords(req.Content)
	node.Type = req.Type
	node.Status = req.Status
	node.Visibility = req.Visibility
	node.IsCommentable = req.IsCommentable
	node.IsPinned = req.IsPinned
	node.Sort = req.Sort

	if err := global.DB.Save(&node).Error; err != nil {
		utils.Fail(c, "保存失败: "+err.Error())
		return
	}

	utils.Ok(c, node)
}

func DeleteNode(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, "ID 格式错误")
		return
	}

	if err := nodeService.DeleteNodeCascade(id); err != nil {
		utils.Fail(c, "删除失败: "+err.Error())
		return
	}

	utils.Ok(c, "删除成功")
}

func ImportNode(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		utils.Fail(c, "未接收到文件")
		return
	}

	f, err := file.Open()
	if err != nil {
		utils.Fail(c, "文件打开失败")
		return
	}
	defer func(f multipart.File) {
		_ = f.Close()
	}(f)

	fileBytes, err := io.ReadAll(f)
	if err != nil {
		utils.Fail(c, "读取文件失败")
		return
	}

	var mdContent []byte
	filename := file.Filename
	ext := strings.ToLower(filepath.Ext(filename))

	if ext == ".zip" {
		zipReader, err := zip.NewReader(bytes.NewReader(fileBytes), int64(len(fileBytes)))
		if err != nil {
			utils.Fail(c, "ZIP 解压失败: "+err.Error())
			return
		}

		var mdFile *zip.File
		imageMap := make(map[string]string)

		for _, zf := range zipReader.File {
			if zf.FileInfo().IsDir() || strings.HasPrefix(zf.Name, "__MACOSX") || strings.HasPrefix(filepath.Base(zf.Name), ".") {
				continue
			}

			zfName := strings.ToLower(zf.Name)
			switch {
			case strings.HasSuffix(zfName, ".md"):
				if mdFile == nil {
					mdFile = zf
				}
			case isImage(zfName):
				imgFile, err := zf.Open()
				if err != nil {
					continue
				}
				uploadedURL, uploadErr := utils.UploadStreamToOSS(imgFile, zf.Name)
				_ = imgFile.Close()
				if uploadErr == nil {
					imageMap[filepath.Base(zf.Name)] = uploadedURL
				}
			}
		}

		if mdFile == nil {
			utils.Fail(c, "ZIP 包中未找到 .md 文件")
			return
		}

		mdReader, err := mdFile.Open()
		if err != nil {
			utils.Fail(c, "读取 Markdown 文件失败")
			return
		}
		mdContent, err = io.ReadAll(mdReader)
		_ = mdReader.Close()
		if err != nil {
			utils.Fail(c, "读取 Markdown 内容失败")
			return
		}
		filename = mdFile.Name

		mdStr := string(mdContent)
		for imageName, imageURL := range imageMap {
			mdStr = strings.ReplaceAll(mdStr, imageName, imageURL)
			encodedName := url.PathEscape(imageName)
			if encodedName != imageName {
				mdStr = strings.ReplaceAll(mdStr, encodedName, imageURL)
			}
		}
		mdContent = []byte(mdStr)
	} else {
		mdContent = fileBytes
	}

	node, err := nodeService.ImportMarkdown(mdContent, filename)
	if err != nil {
		utils.Fail(c, "导入失败: "+err.Error())
		return
	}

	utils.Ok(c, node)
}

func isImage(filename string) bool {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp":
		return true
	default:
		return false
	}
}
