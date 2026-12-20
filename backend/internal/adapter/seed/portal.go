package seed

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Starter articles from the gh-pages v14 portal (55e7395), editable after import.
//
//go:embed portal_articles.json
var portalArticles []byte

// MySQL needs a primary key in the GORM schema to generate the no-op
// assignment for ON DUPLICATE KEY UPDATE. An untyped map leaves it empty.
type portalPost struct {
	ID                                int64 `gorm:"primaryKey"`
	CategoryID                        int64
	Slug, Title, Summary              string
	ContentHTML                       string `gorm:"column:content_html"`
	Lang, Status                      string
	SortOrder                         int
	PublishedAt, CreatedAt, UpdatedAt time.Time
}

func seedPortalArticles(tx *gorm.DB) error {
	var articles []struct{ Category, Slug, Title, Summary, HTML string }
	if err := json.Unmarshal(portalArticles, &articles); err != nil {
		return fmt.Errorf("parse portal articles: %w", err)
	}
	var categories []cmsCategorySeedRow
	if err := tx.Where("lang = ?", "zh-CN").Find(&categories).Error; err != nil {
		return err
	}
	ids := map[string]int64{}
	for _, c := range categories {
		ids[c.Key] = c.ID
	}
	now := time.Now()
	for i, a := range articles {
		id, ok := ids[a.Category]
		if !ok {
			continue
		}
		row := portalPost{CategoryID: id, Slug: a.Slug, Title: a.Title, Summary: a.Summary,
			ContentHTML: a.HTML, Lang: "zh-CN", Status: "published", SortOrder: i + 1, PublishedAt: now, CreatedAt: now, UpdatedAt: now}
		if err := tx.Table("cms_posts").Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "slug"}}, DoNothing: true}).Create(&row).Error; err != nil {
			return fmt.Errorf("initialize article %s: %w", a.Slug, err)
		}
	}
	return nil
}
