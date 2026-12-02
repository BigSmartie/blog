package utils

import (
	"Blog-backend/internal/model"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	slugWhitespace = regexp.MustCompile(`\s+`)
	slugUnsafe     = regexp.MustCompile(`[^\p{L}\p{N}_-]+`)
)

// NormalizeSlug keeps readable characters and only normalizes whitespace.
func NormalizeSlug(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}

	value = slugUnsafe.ReplaceAllString(value, "-")
	value = slugWhitespace.ReplaceAllString(value, "-")
	value = strings.Trim(value, "-_")
	return strings.ToLower(value)
}

// EnsureUniqueNodeSlug guarantees the final slug does not collide with other nodes.
func EnsureUniqueNodeSlug(db *gorm.DB, base string, excludeID uint) (string, error) {
	base = NormalizeSlug(base)
	if base == "" {
		base = uuid.NewString()
	}

	candidate := base
	index := 1
	for {
		var count int64
		query := db.Model(&model.Node{}).Where("slug = ?", candidate)
		if excludeID > 0 {
			query = query.Where("id <> ?", excludeID)
		}

		if err := query.Count(&count).Error; err != nil {
			return "", err
		}

		if count == 0 {
			return candidate, nil
		}

		candidate = fmt.Sprintf("%s-%d", base, index)
		index++
	}
}
