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
		row := map[string]any{"category_id": id, "slug": a.Slug, "title": a.Title, "summary": a.Summary,
			"content_html": a.HTML, "lang": "zh-CN", "status": "published", "sort_order": i + 1, "published_at": now, "created_at": now, "updated_at": now}
		if err := tx.Table("cms_posts").Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "slug"}}, DoNothing: true}).Create(row).Error; err != nil {
			return fmt.Errorf("initialize article %s: %w", a.Slug, err)
		}
	}
	return nil
}
