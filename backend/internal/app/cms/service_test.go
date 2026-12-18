package cms

import (
	"context"
	"testing"

	"xiaoheiplay/internal/app/ports"
	"xiaoheiplay/internal/domain"
)

type homeBlocks struct {
	ports.CMSBlockRepository
	rows []domain.CMSBlock
}

func (r *homeBlocks) ListCMSBlocks(_ context.Context, page, lang string, includeHidden bool) ([]domain.CMSBlock, error) {
	var out []domain.CMSBlock
	for _, row := range r.rows {
		if row.Page == page && row.Lang == lang && (includeHidden || row.Visible) {
			out = append(out, row)
		}
	}
	return out, nil
}

func (r *homeBlocks) CreateCMSBlock(_ context.Context, row *domain.CMSBlock) error {
	r.rows = append(r.rows, *row)
	return nil
}

func TestHiddenHomeBlockIsNotRecreated(t *testing.T) {
	ctx := context.Background()
	repo := &homeBlocks{rows: []domain.CMSBlock{{Page: "home", Lang: "zh-CN", Type: "hero", Visible: false, ContentJSON: "{}"}}}
	service := NewService(nil, nil, repo, nil)
	for _, admin := range []bool{false, false, true} {
		rows, err := service.ListBlocks(ctx, "home", "zh-CN", admin)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, row := range rows {
			if row.Type == "hero" {
				found = true
			}
			if !admin && !row.Visible {
				t.Fatal("private block returned to public client")
			}
		}
		if found != admin || len(repo.rows) != 4 {
			t.Fatalf("admin=%t, hero returned=%t, stored=%d", admin, found, len(repo.rows))
		}
	}
}
