package integration

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"xiaoheiplay/internal/app/ports"
	shared "xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
)

type ReviewRequest struct {
	Action   string   `json:"action" binding:"required,oneof=preview apply undo"`
	Mode     string   `json:"mode" binding:"required,oneof=merge new force"`
	Scopes   []string `json:"scopes" binding:"required,min=1,max=6,unique,dive,oneof=regions lines products images prices stock"`
	LineID   int64    `json:"line_id" binding:"min=0"`
	Revision string   `json:"revision" binding:"omitempty,len=64"`
	Selected []string `json:"selected" binding:"max=20000,unique,dive,max=128"`
	Confirm  bool     `json:"confirm"`
}
type CatalogChange struct {
	Key      string   `json:"key"`
	Region   string   `json:"region"`
	Line     string   `json:"line,omitempty"`
	Product  string   `json:"product,omitempty"`
	Field    string   `json:"field"`
	Before   string   `json:"before"`
	After    string   `json:"after"`
	Reason   string   `json:"reason,omitempty"`
	Checked  bool     `json:"checked"`
	Disabled bool     `json:"disabled,omitempty"`
	Requires []string `json:"requires,omitempty"`
}
type ReviewResult struct {
	Revision string          `json:"revision"`
	Changes  []CatalogChange `json:"changes"`
	Applied  int             `json:"applied"`
	Undo     string          `json:"undo,omitempty"`
}
type upstream struct {
	Lines    []shared.AutomationLine
	Areas    map[int64]shared.AutomationArea
	Products map[int64][]shared.AutomationProduct
	Images   map[int64][]shared.AutomationImage
}

func (q ReviewRequest) has(scope string) bool { return slices.Contains(q.Scopes, scope) }

func (s *Service) fetchCatalog(ctx context.Context, id int64, q ReviewRequest) (upstream, error) {
	u := upstream{Areas: map[int64]shared.AutomationArea{}, Products: map[int64][]shared.AutomationProduct{}, Images: map[int64][]shared.AutomationImage{}}
	cli, e := s.automation.ClientForGoodsType(ctx, id)
	if e != nil {
		return u, e
	}
	lines, e := cli.ListLines(ctx)
	if e != nil {
		return u, e
	}
	if len(lines) == 0 {
		return u, domain.ErrCatalogUnavailable
	}
	u.Lines = slices.Clone(lines)
	slices.SortFunc(u.Lines, func(a, b shared.AutomationLine) int { return compareID(a.ID, b.ID) })
	areas, e := cli.ListAreas(ctx)
	if e == nil {
		for _, a := range areas {
			if a.ID <= 0 {
				continue
			}
			if old, ok := u.Areas[a.ID]; ok && old != a {
				return u, domain.ErrCatalogUnavailable
			}
			u.Areas[a.ID] = a
		}
	}
	imageNames := map[int64]string{}
	found := q.LineID == 0
	for i, l := range u.Lines {
		if l.ID <= 0 || l.AreaID <= 0 || strings.TrimSpace(l.Name) == "" || i > 0 && l.ID == u.Lines[i-1].ID {
			return u, domain.ErrCatalogUnavailable
		}
		if q.LineID != 0 && q.LineID != l.ID {
			continue
		}
		found = true
		if q.has("products") || q.has("prices") || q.has("stock") {
			list, e := cli.ListProducts(ctx, l.ID)
			if e != nil {
				return u, e
			}
			list = slices.Clone(list)
			slices.SortFunc(list, func(a, b shared.AutomationProduct) int { return compareID(a.ID, b.ID) })
			for j, v := range list {
				if v.ID <= 0 || j > 0 && list[j-1].ID == v.ID {
					return u, domain.ErrCatalogUnavailable
				}
			}
			u.Products[l.ID] = list
		}
		if q.has("images") {
			imgs, e := cli.ListImages(ctx, l.ID)
			if e != nil {
				if ctx.Err() != nil {
					return u, ctx.Err()
				}
				continue
			}
			imgs = slices.Clone(imgs)
			slices.SortFunc(imgs, func(a, b shared.AutomationImage) int { return compareID(a.ImageID, b.ImageID) })
			for j, img := range imgs {
				if old, exists := imageNames[img.ImageID]; exists && old != img.Name {
					return u, domain.ErrCatalogUnavailable
				}
				imageNames[img.ImageID] = img.Name
				if img.ImageID <= 0 || strings.TrimSpace(img.Name) == "" || j > 0 && imgs[j-1].ImageID == img.ImageID {
					return u, domain.ErrCatalogUnavailable
				}
			}
			u.Images[l.ID] = imgs
		}
	}
	if !found {
		return u, domain.ErrCatalogUnavailable
	}
	return u, nil
}
func compareID(a, b int64) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

type binding struct {
	ID         int64
	Name, Code string
	Parent     int64
}
type metadata struct {
	Source string
	Links  map[string]binding
	Serial uint64
}
type snapshot struct {
	Goods    domain.GoodsType
	Regions  map[int64]domain.Region
	Lines    map[int64]domain.PlanGroup
	Products map[int64]domain.Package
	Images   map[int64]domain.SystemImage
	Links    map[int64][]int64
	Shared   map[int64]bool
	Meta     metadata
}
type undoRecord struct {
	Before snapshot
	After  string
	Keys   []string
}

func digest(v any) string { b, _ := json.Marshal(v); return fmt.Sprintf("%x", sha256.Sum256(b)) }
func sourceKey(g domain.GoodsType) string {
	return g.AutomationCategory + "/" + g.AutomationPluginID + "/" + g.AutomationInstanceID
}
func readCatalog(ctx context.Context, r ports.CatalogReviewStore, id int64) (snapshot, string, error) {
	d := snapshot{Regions: map[int64]domain.Region{}, Lines: map[int64]domain.PlanGroup{}, Products: map[int64]domain.Package{}, Images: map[int64]domain.SystemImage{}, Shared: map[int64]bool{}}
	g, e := r.GetGoodsType(ctx, id)
	if e != nil {
		return d, "", e
	}
	d.Goods = g
	b, undo, e := r.CatalogMetadata(ctx, id)
	if e != nil {
		return d, "", e
	}
	d.Meta = metadata{Source: sourceKey(g), Links: map[string]binding{}}
	if b != "" {
		if e = json.Unmarshal([]byte(b), &d.Meta); e != nil {
			return d, "", e
		}
	}
	if d.Meta.Source != sourceKey(g) || d.Meta.Links == nil {
		return d, "", domain.ErrCatalogSource
	}
	regions, e := r.ListRegions(ctx)
	if e != nil {
		return d, "", e
	}
	for _, v := range regions {
		if v.GoodsTypeID == id {
			d.Regions[v.ID] = v
		}
	}
	lines, e := r.ListPlanGroups(ctx)
	if e != nil {
		return d, "", e
	}
	for _, v := range lines {
		if v.GoodsTypeID == id {
			d.Lines[v.ID] = v
		} else if v.LineID > 0 {
			d.Shared[v.LineID] = true
		}
	}
	products, e := r.ListPackages(ctx)
	if e != nil {
		return d, "", e
	}
	for _, v := range products {
		if v.GoodsTypeID == id {
			d.Products[v.ID] = v
		}
	}
	images, e := r.ListAllSystemImages(ctx)
	if e != nil {
		return d, "", e
	}
	for _, v := range images {
		d.Images[v.ID] = v
	}
	d.Links, e = r.CatalogImageLinks(ctx)
	return d, undo, e
}
func (s *Service) ReviewCatalog(ctx context.Context, id int64, q ReviewRequest) (out ReviewResult, err error) {
	r, ok := s.catalog.(ports.CatalogReviewStore)
	if !ok {
		return out, domain.ErrNotSupported
	}
	if q.Action != "preview" && q.Action != "apply" && q.Action != "undo" || len(q.Scopes) == 0 {
		return out, domain.ErrInvalidInput
	}
	if q.Action == "apply" && (len(q.Selected) == 0 || q.Mode == "force" && !q.Confirm) {
		return out, domain.ErrCatalogSelection
	}
	var u upstream
	g, err := r.GetGoodsType(ctx, id)
	if err != nil {
		return out, err
	}
	if q.Action != "undo" {
		u, err = s.fetchCatalog(ctx, id, q)
		if err != nil {
			return out, err
		}
	}
	run := func(tx ports.CatalogReviewStore) error {
		d, undo, e := readCatalog(ctx, tx, id)
		if e != nil {
			return e
		}
		if g != d.Goods {
			return domain.ErrCatalogStale
		}
		var log undoRecord
		if undo != "" {
			if e = json.Unmarshal([]byte(undo), &log); e != nil {
				return e
			}
			if log.After == digest(d) {
				out.Undo = log.After
			}
		}
		if q.Action == "undo" {
			if !q.Confirm || out.Undo == "" || q.Revision != out.Undo {
				return domain.ErrCatalogStale
			}
			if e = restoreCatalog(ctx, tx, d, log.Before); e != nil {
				return e
			}
			meta := log.Before.Meta
			meta.Serial = d.Meta.Serial + 1
			b, e := json.Marshal(meta)
			if e != nil {
				return e
			}
			out.Applied = len(log.Keys)
			out.Undo = ""
			return tx.SaveCatalogMetadata(ctx, id, string(b), "")
		}
		out.Revision = digest([]any{d, u, q.Mode, q.Scopes, q.LineID})
		if q.Action == "apply" && out.Revision != q.Revision {
			return domain.ErrCatalogStale
		}
		p := newPlanner(ctx, tx, d, u, q)
		p.plan()
		if p.err != nil {
			return p.err
		}
		out.Changes = p.rows
		if q.Action == "preview" {
			return nil
		}
		for _, key := range q.Selected {
			if !p.done[key] {
				return domain.ErrCatalogSelection
			}
		}
		out.Applied = len(p.done)
		p.meta.Serial++
		b, e := json.Marshal(p.meta)
		if e != nil {
			return e
		}
		after, _, e := readCatalog(ctx, tx, id)
		if e != nil {
			return e
		}
		after.Meta = p.meta
		out.Undo = digest(after)
		data, e := json.Marshal(undoRecord{Before: d, After: out.Undo, Keys: q.Selected})
		if e != nil {
			return e
		}
		return tx.SaveCatalogMetadata(ctx, id, string(b), string(data))
	}
	if q.Action == "preview" {
		err = run(r)
	} else {
		err = r.WithCatalogLock(ctx, id, run)
		status := "ok"
		if err != nil {
			status = "failed"
		}
		s.appendSyncLog(ctx, "catalog", q.Action+"_"+q.Mode, status, fmt.Sprintf("goods_type_id=%d revision=%.12s count=%d keys=%.700s", id, q.Revision, len(q.Selected), strings.Join(q.Selected, ",")))
	}
	return
}

// RegionBindings is used by the admin list only. Never infer an ID from editable codes.
func (s *Service) RegionBindings(ctx context.Context, id int64) (map[int64]int64, error) {
	r, ok := s.catalog.(ports.CatalogReviewStore)
	if !ok {
		return nil, domain.ErrNotSupported
	}
	raw, _, err := r.CatalogMetadata(ctx, id)
	if err != nil || raw == "" {
		return nil, err
	}
	var m metadata
	if err = json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, err
	}
	g, err := r.GetGoodsType(ctx, id)
	if err != nil {
		return nil, err
	}
	if sourceKey(g) != m.Source {
		return nil, domain.ErrCatalogSource
	}
	ids := map[int64]int64{}
	for k, b := range m.Links {
		var local int64
		if _, err = fmt.Sscanf(k, "region/%d", &local); err == nil {
			ids[local] = b.ID
		}
	}
	return ids, nil
}
