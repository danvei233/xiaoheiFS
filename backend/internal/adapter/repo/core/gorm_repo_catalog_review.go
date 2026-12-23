package repo

import (
	"context"
	"encoding/json"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"xiaoheiplay/internal/app/ports"
	"xiaoheiplay/internal/domain"
)

type catalogReviewRow struct {
	GoodsTypeID int64 `gorm:"primaryKey;autoIncrement:false"`
	Bindings    string
	Undo        string
}

func (catalogReviewRow) TableName() string { return "catalog_reviews" }

func (r *GormRepo) WithCatalogLock(ctx context.Context, id int64, fn func(ports.CatalogReviewStore) error) error {
	return r.gdb.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Image identifiers are shared. Always acquire locks in the same order.
		for _, model := range []any{&goodsTypeRow{}, &regionRow{}, &planGroupRow{}, &packageRow{}, &systemImageRow{}, &lineSystemImageRow{}} {
			q := tx.Model(model).Clauses(clause.Locking{Strength: "UPDATE"}).Order("id")
			switch model.(type) {
			case *goodsTypeRow:
				q = q.Where("id = ?", id)
			case *regionRow, *packageRow:
				q = q.Where("goods_type_id = ?", id)
			}
			var ids []int64
			if err := q.Pluck("id", &ids).Error; err != nil {
				return err
			}
		}
		return fn(NewGormRepo(tx))
	})
}
func (r *GormRepo) CatalogMetadata(ctx context.Context, id int64) (string, string, error) {
	var row catalogReviewRow
	err := r.gdb.WithContext(ctx).Where("goods_type_id = ?", id).Limit(1).Find(&row).Error
	return row.Bindings, row.Undo, err
}
func (r *GormRepo) SaveCatalogMetadata(ctx context.Context, id int64, b, u string) error {
	return r.gdb.WithContext(ctx).Clauses(clause.OnConflict{UpdateAll: true}).Create(&catalogReviewRow{id, b, u}).Error
}
func (r *GormRepo) CatalogImageLinks(ctx context.Context) (map[int64][]int64, error) {
	var rows []lineSystemImageRow
	if err := r.gdb.WithContext(ctx).Order("line_id, system_image_id").Find(&rows).Error; err != nil {
		return nil, err
	}
	links := map[int64][]int64{}
	for _, v := range rows {
		links[v.LineID] = append(links[v.LineID], v.SystemImageID)
	}
	return links, nil
}
func (r *GormRepo) SetCatalogPause(ctx context.Context, id int64, v bool) error {
	return r.gdb.WithContext(ctx).Model(&planGroupRow{}).Where("id = ?", id).UpdateColumn("upstream_paused", boolToInt(v)).Error
}
func (r *GormRepo) SetCatalogQuotas(ctx context.Context, id int64, v *domain.PackageQuotas) error {
	var value any
	if v != nil {
		data, err := json.Marshal(v)
		if err != nil {
			return err
		}
		value = string(data)
	}
	return r.gdb.WithContext(ctx).Model(&packageRow{}).Where("id = ?", id).UpdateColumn("upstream_quotas", value).Error
}
