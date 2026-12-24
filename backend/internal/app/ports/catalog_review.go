package ports

import (
	"context"
	"xiaoheiplay/internal/domain"
)

// CatalogReviewStore keeps preview validation and all selected writes in one transaction.
type CatalogReviewStore interface {
	CatalogRepository
	SystemImageRepository
	GetGoodsType(context.Context, int64) (domain.GoodsType, error)
	WithCatalogLock(context.Context, int64, func(CatalogReviewStore) error) error
	CatalogMetadata(context.Context, int64) (string, string, error)
	SaveCatalogMetadata(context.Context, int64, string, string) error
	CatalogImageLinks(context.Context) (map[int64][]int64, error)
	SetCatalogPause(context.Context, int64, bool) error
	SetCatalogQuotas(context.Context, int64, *domain.PackageQuotas) error
}
