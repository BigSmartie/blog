package service

import (
	"Blog-backend/global"
	"Blog-backend/internal/model"
	"Blog-backend/pkg/utils"
	"strings"
	"sync"
	"time"

	"github.com/adrg/frontmatter"
	"gorm.io/gorm"
)

var visitCache sync.Map

type NodeService struct{}

func (s *NodeService) GetNodeTree(isVisitor bool) ([]*model.Node, error) {
	var nodes []*model.Node

	db := global.DB.Model(&model.Node{}).Omit("content")
	if isVisitor {
		db = db.Where("status = ? AND visibility = ?", 2, 1)
	}

	if err := db.Order("is_pinned desc, sort asc, created_at desc, id desc").Find(&nodes).Error; err != nil {
		return nil, err
	}

	return buildTree(nodes), nil
}

func (s *NodeService) GetNodeDetail(slug string, isVisitor bool, cacheKey string) (*model.Node, error) {
	var node model.Node

	db := global.DB.Model(&model.Node{})
	if isVisitor {
		db = db.Where("status = ? AND visibility = ?", 2, 1)
	}

	if err := db.Where("slug = ?", strings.TrimSpace(slug)).First(&node).Error; err != nil {
		return nil, err
	}

	if node.Type == 2 {
		var subNodes []*model.Node
		subDB := global.DB.Model(&model.Node{}).Omit("content").Where("parent_id = ?", node.ID)
		if isVisitor {
			subDB = subDB.Where("status = ? AND visibility = ?", 2, 1)
		}
		if err := subDB.Order("is_pinned desc, sort asc, created_at desc, id desc").Find(&subNodes).Error; err != nil {
			return nil, err
		}
		node.Children = subNodes
	}

	if node.Type == 1 && node.Slug != "home" && isVisitor && shouldCountVisit(cacheKey) {
		if err := global.DB.Model(&model.Node{}).
			Where("id = ?", node.ID).
			UpdateColumn("view_count", gorm.Expr("view_count + ?", 1)).Error; err == nil {
			node.ViewCount++
		}
	}

	return &node, nil
}

func shouldCountVisit(cacheKey string) bool {
	if cacheKey == "" {
		return false
	}

	if value, found := visitCache.Load(cacheKey); found {
		if seenAt, ok := value.(time.Time); ok && time.Since(seenAt) < 24*time.Hour {
			return false
		}
	}

	visitCache.Store(cacheKey, time.Now())
	return true
}

func buildTree(nodes []*model.Node) []*model.Node {
	nodeMap := make(map[uint]*model.Node, len(nodes))
	for _, item := range nodes {
		item.Children = []*model.Node{}
		nodeMap[item.ID] = item
	}

	roots := make([]*model.Node, 0)
	for _, item := range nodes {
		if item.ParentID == 0 {
			roots = append(roots, item)
			continue
		}

		parent, ok := nodeMap[item.ParentID]
		if !ok {
			roots = append(roots, item)
			continue
		}
		parent.Children = append(parent.Children, item)
	}

	return roots
}

func (s *NodeService) SearchNodes(keyword string, isVisitor bool) ([]*model.Node, error) {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return []*model.Node{}, nil
	}

	var nodes []*model.Node
	db := global.DB.Model(&model.Node{}).Where("type = ?", 1)
	if isVisitor {
		db = db.Where("status = ? AND visibility = ?", 2, 1)
	}

	terms := strings.Fields(keyword)
	if len(terms) == 0 {
		terms = []string{keyword}
	}
	if len(terms) > 5 {
		terms = terms[:5]
	}

	for _, term := range terms {
		like := "%" + term + "%"
		db = db.Where("(title LIKE ? OR content LIKE ?)", like, like)
	}

	err := db.Order("updated_at desc, created_at desc").
		Limit(20).
		Find(&nodes).Error
	return nodes, err
}

func (s *NodeService) GetRecentNodes(limit int) ([]*model.Node, error) {
	if limit <= 0 || limit > 20 {
		limit = 10
	}

	var nodes []*model.Node
	err := global.DB.Model(&model.Node{}).
		Omit("content").
		Where("status = ? AND visibility = ? AND type = ? AND slug <> ?", 2, 1, 1, "home").
		Order("updated_at desc, created_at desc").
		Limit(limit).
		Find(&nodes).Error
	return nodes, err
}

func (s *NodeService) ImportMarkdown(fileContent []byte, filename string) (*model.Node, error) {
	var meta struct {
		Title       string `yaml:"title"`
		Slug        string `yaml:"slug"`
		Summary     string `yaml:"summary"`
		Description string `yaml:"description"`
		Date        string `yaml:"date"`
		Visibility  string `yaml:"visibility"`
		Status      string `yaml:"status"`
		Cover       string `yaml:"cover"`
		Pinned      bool   `yaml:"pinned"`
		IsPinned    bool   `yaml:"is_pinned"`
	}

	rest, err := frontmatter.Parse(strings.NewReader(string(fileContent)), &meta)
	realContent := string(rest)
	if err != nil {
		realContent = string(fileContent)
	}

	title := strings.TrimSpace(meta.Title)
	if title == "" {
		title = strings.TrimSuffix(filename, ".md")
	}

	slugBase := meta.Slug
	if strings.TrimSpace(slugBase) == "" {
		slugBase = title
	}

	slug, err := utils.EnsureUniqueNodeSlug(global.DB, slugBase, 0)
	if err != nil {
		return nil, err
	}

	cover := strings.TrimSpace(meta.Cover)
	if cover == "" {
		cover = utils.ExtractFirstImage(realContent)
	}
	rawSummary := strings.TrimSpace(meta.Summary)
	if rawSummary == "" {
		rawSummary = strings.TrimSpace(meta.Description)
	}

	node := &model.Node{
		Title:      title,
		Summary:    utils.ExtractSummary(realContent, rawSummary, 140),
		Content:    realContent,
		Slug:       slug,
		Cover:      cover,
		WordCount:  utils.CountMarkdownWords(realContent),
		IsPinned:   meta.Pinned || meta.IsPinned,
		Type:       1,
		Status:     2,
		Visibility: 1,
	}

	if strings.EqualFold(strings.TrimSpace(meta.Visibility), "private") {
		node.Visibility = 2
	}
	if strings.EqualFold(strings.TrimSpace(meta.Status), "draft") {
		node.Status = 1
	}

	if parsedTime, ok := parseMarkdownTime(meta.Date); ok {
		node.CreatedAt = parsedTime
		node.UpdatedAt = parsedTime
	}

	if err := global.DB.Create(node).Error; err != nil {
		return nil, err
	}

	return node, nil
}

func parseMarkdownTime(value string) (time.Time, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, false
	}

	layouts := []string{
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
		"2006/01/02",
	}

	for _, layout := range layouts {
		if parsed, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return parsed, true
		}
	}

	return time.Time{}, false
}

func (s *NodeService) DeleteNodeCascade(id int) error {
	if id <= 0 {
		return nil
	}

	return global.DB.Transaction(func(tx *gorm.DB) error {
		descendantIDs, err := collectNodeIDs(tx, uint(id))
		if err != nil {
			return err
		}
		if len(descendantIDs) == 0 {
			return nil
		}

		if err := tx.Where("node_id IN ?", descendantIDs).Delete(&model.Comment{}).Error; err != nil {
			return err
		}

		return tx.Where("id IN ?", descendantIDs).Delete(&model.Node{}).Error
	})
}

func collectNodeIDs(tx *gorm.DB, rootID uint) ([]uint, error) {
	queue := []uint{rootID}
	ids := make([]uint, 0, 8)

	for len(queue) > 0 {
		currentID := queue[0]
		queue = queue[1:]
		ids = append(ids, currentID)

		var children []uint
		if err := tx.Model(&model.Node{}).Where("parent_id = ?", currentID).Pluck("id", &children).Error; err != nil {
			return nil, err
		}
		queue = append(queue, children...)
	}

	return ids, nil
}
