package goodstype

import (
	"context"
	"encoding/json"
	"xiaoheiplay/internal/app/ports"
	"xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/pkg/provider"
)

type profileReader interface {
	GoodsProvider(context.Context, ports.GoodsTypeRepository, domain.GoodsType) (provider.Schema, error)
}

func (s *Service) Provider(ctx context.Context, gt domain.GoodsType) (provider.Schema, error) {
	if source, ok := s.connections.(profileReader); ok {
		return source.GoodsProvider(ctx, s.repo, gt)
	}
	return provider.Schema{}, nil
}
func (s *Service) SetPlan(ctx context.Context, p *domain.Package, values provider.Values) error {
	if values == nil {
		return nil
	}
	before := shared.Values(p.ProviderValues)
	var schema provider.Schema
	if gt, e := s.repo.GetGoodsType(ctx, p.GoodsTypeID); e == nil {
		schema, _ = s.Provider(ctx, gt)
	}
	if err := schema.Validate(values, before); err != nil {
		return err
	}
	if err := shared.CheckPlan(schema, values, p.DiskGB); err != nil {
		return err
	}
	raw, err := json.Marshal(values)
	if err != nil {
		return err
	}
	p.ProviderValues = string(raw)
	return nil
}
