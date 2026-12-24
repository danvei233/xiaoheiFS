package cms

import (
	"context"
	_ "embed"
	"encoding/json"
	"strings"

	"xiaoheiplay/internal/domain"
)

type defaultCMSBlock struct {
	Page      string
	Type      string
	Title     string
	Subtitle  string
	Lang      string
	SortOrder int
	Visible   bool
	Content   map[string]any
}

//go:embed portal_blocks.json
var portalBlocks []byte

func defaultCMSBlocks(page, lang string) []defaultCMSBlock {
	if lang == "" {
		lang = "zh-CN"
	}
	var all, rows []defaultCMSBlock
	if err := json.Unmarshal(portalBlocks, &all); err != nil {
		return nil
	}
	for _, row := range all {
		if strings.EqualFold(row.Page, page) {
			row.Lang = lang
			rows = append(rows, row)
		}
	}
	return rows
}

func (s *Service) ensureDefaultBlocks(ctx context.Context, page, lang string, existing []domain.CMSBlock) ([]domain.CMSBlock, error) {
	defaults := defaultCMSBlocks(page, lang)
	if len(defaults) == 0 {
		return existing, nil
	}
	// Index defaults by type for quick lookup.
	defaultByType := make(map[string]defaultCMSBlock, len(defaults))
	for _, def := range defaults {
		defaultByType[def.Type] = def
	}

	isEffectivelyEmptyJSON := func(raw string) bool {
		if strings.TrimSpace(raw) == "" {
			return true
		}
		var v any
		if err := json.Unmarshal([]byte(raw), &v); err != nil {
			// If it's not valid JSON, treat as empty so we can repair it.
			return true
		}
		switch t := v.(type) {
		case nil:
			return true
		case map[string]any:
			return len(t) == 0
		case []any:
			return len(t) == 0
		default:
			return false
		}
	}

	changed := false
	existingTypes := make(map[string]bool, len(existing))
	for _, item := range existing {
		existingTypes[item.Type] = true

		// If the block exists but its content is empty/invalid, backfill from defaults.
		if def, ok := defaultByType[item.Type]; ok && len(def.Content) > 0 && isEffectivelyEmptyJSON(item.ContentJSON) {
			contentJSON, _ := json.Marshal(def.Content)
			item.ContentJSON = string(contentJSON)
			if item.Title == "" {
				item.Title = def.Title
			}
			if item.Subtitle == "" {
				item.Subtitle = def.Subtitle
			}
			if item.SortOrder == 0 {
				item.SortOrder = def.SortOrder
			}
			// Respect user toggles: don't override Visible if it was explicitly set false.
			if item.Visible {
				item.Visible = def.Visible
			}
			if err := s.blocks.UpdateCMSBlock(ctx, item); err != nil {
				return existing, err
			}
			changed = true
		}
	}

	// Create any missing default blocks.
	for _, def := range defaults {
		if existingTypes[def.Type] {
			continue
		}
		contentJSON, _ := json.Marshal(def.Content)
		block := domain.CMSBlock{
			Page:        def.Page,
			Type:        def.Type,
			Title:       def.Title,
			Subtitle:    def.Subtitle,
			ContentJSON: string(contentJSON),
			CustomHTML:  "",
			Lang:        def.Lang,
			Visible:     def.Visible,
			SortOrder:   def.SortOrder,
		}
		if err := s.blocks.CreateCMSBlock(ctx, &block); err != nil {
			return existing, err
		}
		existing = append(existing, block)
		changed = true
	}
	if !changed {
		return existing, nil
	}
	return s.blocks.ListCMSBlocks(ctx, page, lang, true)
}
