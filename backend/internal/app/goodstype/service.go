package goodstype

import (
	"context"
	"strings"

	appports "xiaoheiplay/internal/app/ports"
	appshared "xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
)

// Connections keeps credentials on the goods type and controls its isolated runtime.
type Connections interface {
	EncodeGoodsConfig(context.Context, string, string, string) (string, error)
	RedactedGoodsConfig(context.Context, domain.GoodsType) (string, error)
	GoodsCapabilities(domain.GoodsType, bool) (*appshared.PluginAutomationCapability, error)
	StopGoods(int64)
}

type Service struct {
	connections Connections
	repo        appports.GoodsTypeRepository
	plugins     appports.PluginInstallationRepository
}

func NewService(repo appports.GoodsTypeRepository, plugins appports.PluginInstallationRepository) *Service {
	return &Service{repo: repo, plugins: plugins}
}

func (s *Service) List(ctx context.Context) ([]domain.GoodsType, error) {
	if s.repo == nil {
		return nil, appshared.ErrInvalidInput
	}
	return s.repo.ListGoodsTypes(ctx)
}

func (s *Service) Get(ctx context.Context, id int64) (domain.GoodsType, error) {
	if s.repo == nil || id <= 0 {
		return domain.GoodsType{}, appshared.ErrInvalidInput
	}
	return s.repo.GetGoodsType(ctx, id)
}

func (s *Service) WithConnections(c Connections) *Service {
	s.connections = c
	return s
}

func (s *Service) Config(ctx context.Context, gt domain.GoodsType) (string, error) {
	if s.connections == nil {
		return "", domain.ErrPluginsDisabled
	}
	return s.connections.RedactedGoodsConfig(ctx, gt)
}

func (s *Service) Capabilities(gt domain.GoodsType, enabled bool) (*appshared.PluginAutomationCapability, error) {
	if s.connections == nil {
		return nil, domain.ErrPluginsDisabled
	}
	return s.connections.GoodsCapabilities(gt, enabled)
}

func (s *Service) Save(ctx context.Context, gt *domain.GoodsType, config *string) error {
	if s.repo == nil || gt == nil || gt.ID < 0 {
		return appshared.ErrInvalidInput
	}
	gt.Name = strings.TrimSpace(gt.Name)
	gt.Code = strings.TrimSpace(gt.Code)
	gt.AutomationPluginID = strings.TrimSpace(gt.AutomationPluginID)
	gt.AutomationCategory = "automation"
	if gt.Name == "" || gt.AutomationPluginID == "" {
		return appshared.ErrInvalidInput
	}
	var old domain.GoodsType
	if gt.ID > 0 {
		var err error
		old, err = s.repo.GetGoodsType(ctx, gt.ID)
		if err != nil {
			return err
		}
	}
	gt.AutomationInstanceID = "default"
	gt.AutomationConfigCipher = ""
	if old.AutomationPluginID == gt.AutomationPluginID && old.AutomationInstanceID != "" {
		// Keep pre-existing installation bindings, including non-default ones.
		gt.AutomationInstanceID = old.AutomationInstanceID
		gt.AutomationConfigCipher = old.AutomationConfigCipher
	}
	if s.plugins == nil {
		return domain.ErrPluginsDisabled
	}
	if _, err := s.plugins.GetPluginInstallation(ctx, "automation", gt.AutomationPluginID, gt.AutomationInstanceID); err != nil {
		return domain.ErrAutomationPluginInstanceNotFound
	}
	if config != nil {
		if s.connections == nil {
			return domain.ErrPluginsDisabled
		}
		enc, err := s.connections.EncodeGoodsConfig(ctx, gt.AutomationPluginID, gt.AutomationConfigCipher, *config)
		if err != nil {
			return err
		}
		gt.AutomationConfigCipher = enc
	} else if old.ID == 0 || old.AutomationPluginID != gt.AutomationPluginID {
		return domain.ErrUseGoodsConfig
	}
	if gt.ID == 0 {
		return s.repo.CreateGoodsType(ctx, gt)
	}
	if err := s.repo.UpdateGoodsType(ctx, *gt); err != nil {
		return err
	}
	if s.connections != nil && old.AutomationConfigCipher != gt.AutomationConfigCipher {
		s.connections.StopGoods(gt.ID)
	}
	return nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if s.repo == nil || id <= 0 {
		return appshared.ErrInvalidInput
	}
	if err := s.repo.DeleteGoodsType(ctx, id); err != nil {
		return err
	}
	if s.connections != nil {
		s.connections.StopGoods(id)
	}
	return nil
}
