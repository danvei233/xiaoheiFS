package integration

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"xiaoheiplay/internal/app/ports"
	shared "xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
)

type planner struct {
	ctx                      context.Context
	tx                       ports.CatalogReviewStore
	local                    snapshot
	up                       upstream
	q                        ReviewRequest
	meta                     metadata
	rows                     []CatalogChange
	region, line, product    string
	deps                     []string
	defaults, selected, done map[string]bool
	images                   map[int64]domain.SystemImage
	err                      error
}

func newPlanner(ctx context.Context, r ports.CatalogReviewStore, d snapshot, u upstream, q ReviewRequest) *planner {
	p := &planner{ctx: ctx, tx: r, local: d, up: u, q: q, meta: d.Meta, images: map[int64]domain.SystemImage{}, defaults: map[string]bool{}, selected: map[string]bool{}, done: map[string]bool{}, rows: []CatalogChange{}}
	p.meta.Links = maps.Clone(d.Meta.Links)
	for _, k := range q.Selected {
		p.selected[k] = true
	}
	for _, img := range d.Images {
		p.images[img.ImageID] = img
	}
	return p
}
func (p *planner) fail(e error) {
	if p.err == nil {
		p.err = e
	}
}
func (p *planner) offer(key, field, before, after, note string, checked, disabled bool) bool {
	if p.err != nil {
		return false
	}
	if _, ok := p.defaults[key]; ok {
		p.err = domain.ErrCatalogUnavailable
		return false
	}
	for _, k := range p.deps {
		v, ok := p.defaults[k]
		if !ok {
			disabled = true
		}
		if !v {
			checked = false
		}
	}
	checked = checked && !disabled
	p.defaults[key] = checked
	p.rows = append(p.rows, CatalogChange{key, p.region, p.line, p.product, field, before, after, note, checked, disabled, slices.Clone(p.deps)})
	if p.q.Action != "apply" || !p.selected[key] {
		return false
	}
	for _, k := range p.deps {
		if !p.done[k] {
			p.err = domain.ErrCatalogSelection
			return false
		}
	}
	if disabled {
		p.err = domain.ErrCatalogSelection
		return false
	}
	p.done[key] = true
	return true
}
func (p *planner) field(key, label, before, after string, follow bool) bool {
	if before == after || p.q.Mode == "new" {
		return false
	}
	note := "跟随上游"
	if !follow {
		note = "保留本地设置，选中后恢复跟随"
	}
	return p.offer(key, label, before, after, note, follow || p.q.Mode == "force", false)
}
func ref(kind string, id int64) string   { return fmt.Sprintf("%s/%d", kind, id) }
func title(name string, id int64) string { return fmt.Sprintf("%s · #%d", name, id) }
func (p *planner) plan() {
	groups := map[int64][]shared.AutomationLine{}
	seen := map[int64]bool{}
	plans := map[int64]domain.PlanGroup{}
	for _, v := range p.local.Lines {
		if v.LineID > 0 {
			if _, exists := plans[v.LineID]; exists {
				p.err = domain.ErrCatalogUnavailable
				return
			}
			plans[v.LineID] = v
		}
	}
	links := map[int64]int64{}
	for id := range p.local.Regions {
		if a := p.meta.Links[ref("region", id)].ID; a > 0 {
			if links[a] != 0 {
				p.err = domain.ErrCatalogUnavailable
				return
			}
			links[a] = id
		}
	}
	// Existing line IDs are evidence for a renumbering, never a name-only match.
	candidates, reverse := map[int64]int64{}, map[int64]int64{}
	record := func(m map[int64]int64, k, v int64) {
		if m[k] != 0 && m[k] != v {
			m[k] = -1
		} else {
			m[k] = v
		}
	}
	for _, l := range p.up.Lines {
		groups[l.AreaID] = append(groups[l.AreaID], l)
		seen[l.ID] = true
		if id := plans[l.ID].RegionID; id > 0 {
			record(candidates, l.AreaID, id)
			record(reverse, id, l.AreaID)
		}
	}
	for _, a := range slices.Sorted(maps.Keys(groups)) {
		ls := groups[a]
		if p.q.LineID != 0 && !slices.ContainsFunc(ls, func(l shared.AutomationLine) bool { return l.ID == p.q.LineID }) {
			continue
		}
		p.region = title(p.up.Areas[a].Name, a)
		p.line = ""
		p.product = ""
		p.deps = nil
		r, dep, ok := p.area(a, ls, links[a], candidates[a], reverse, groups)
		if !ok {
			continue
		}
		for _, l := range ls {
			if p.q.LineID != 0 && p.q.LineID != l.ID {
				continue
			}
			p.line = title(l.Name, l.ID)
			p.product = ""
			p.deps = nil
			plan, allowed := p.planLine(l, r, dep, plans[l.ID])
			if !allowed {
				continue
			}
			if p.q.has("products") || p.q.has("prices") || p.q.has("stock") {
				p.planProducts(l.ID, plan)
			}
			p.product = ""
			if p.q.has("images") {
				p.planImages(l.ID)
			}
		}
	}
	if !p.q.has("lines") || p.q.LineID != 0 || p.q.Mode == "new" {
		return
	}
	for _, id := range slices.Sorted(maps.Keys(plans)) {
		v := plans[id]
		if seen[id] || v.UpstreamPaused {
			continue
		}
		p.region = p.local.Regions[v.RegionID].Name
		p.line = title(v.Name, id)
		p.product = ""
		p.deps = nil
		if p.offer(ref("line", id)+"/pause", "上游未返回该线路", "可售", "暂停新购", "可能仅返回部分目录，核对后再暂停", false, false) {
			p.fail(p.tx.SetCatalogPause(p.ctx, v.ID, true))
		}
	}
}
func (p *planner) area(a int64, ls []shared.AutomationLine, local, candidate int64, reverse map[int64]int64, groups map[int64][]shared.AutomationLine) (domain.Region, string, bool) {
	area, known := p.up.Areas[a]
	name := strings.TrimSpace(area.Name)
	real := name != "" && name != fmt.Sprintf("Area %d", a) && name != fmt.Sprintf("地区 %d", a)
	if !real {
		name = fmt.Sprintf("地区 %d", a)
	}
	code := fmt.Sprintf("area-%d", a)
	key := ref("area", a)
	p.region = title(name, a)
	var owner int64
	for id, r := range p.local.Regions {
		if strings.EqualFold(code, r.Code) {
			owner = id
		}
	}
	if local == 0 && candidate > 0 {
		old := p.meta.Links[ref("region", candidate)].ID
		if old != 0 && len(groups[old]) > 0 {
			candidate = 0
		}
	}
	if local == 0 {
		if candidate < 0 || candidate > 0 && (reverse[candidate] != a || p.local.Regions[candidate].ID == 0 || owner != 0 && owner != candidate) {
			p.offer(key, "地区绑定冲突", "多个可能的归属", code, "请先核对本地线路和地区编号", false, true)
			return domain.Region{}, "", false
		}
		local = candidate
		if local == 0 && owner != 0 {
			if p.meta.Links[ref("region", owner)].ID != 0 || reverse[owner] != 0 {
				p.offer(key, "代码已占用", code, name, "不能覆盖其他地区", false, true)
				return domain.Region{}, "", false
			}
			local = owner
		}
	}
	r := p.local.Regions[local]
	if local == 0 {
		if !p.q.has("regions") {
			p.offer(key, "缺少地区", "", code, "需要同时选择地区", false, true)
			return r, "", false
		}
		active := area.State == 1
		if !known {
			active = slices.ContainsFunc(ls, func(l shared.AutomationLine) bool { return l.State == 1 })
		}
		r = domain.Region{Code: code, Name: name, Active: active, GoodsTypeID: p.local.Goods.ID}
		if p.offer(key, "新增地区", "", name+" / "+code, "", true, false) {
			if e := p.tx.CreateRegion(p.ctx, &r); e != nil {
				p.fail(e)
				return r, key, false
			}
			if !active {
				p.fail(p.tx.SetRegionActive(p.ctx, r.ID, false))
			}
			p.meta.Links[ref("region", r.ID)] = binding{ID: a, Name: name, Code: code}
		}
		return r, key, true
	}
	p.region = title(r.Name, a)
	if !p.q.has("regions") || p.q.Mode == "new" {
		return r, "", true
	}
	mk := ref("region", local)
	b := p.meta.Links[mk]
	dep := ""
	if b.ID != a {
		dep = key + "/bind"
		original := b.ID
		auto := original == 0 && r.Code == code && candidate == local
		if original == 0 {
			b.Name = name
			b.Code = code
		}
		if p.offer(dep, "绑定上游地区", fmt.Sprintf("%s（本地 #%d）", r.Code, r.ID), title(name, a), "仅绑定编号，不改名称和代码", auto, false) {
			b.ID = a
			p.meta.Links[mk] = b
		}
		p.deps = []string{dep}
	}
	if real && p.field(key+"/name", "地区名称", r.Name, name, r.Name == b.Name || r.Name == fmt.Sprintf("Area %d", a) || r.Name == fmt.Sprintf("地区 %d", a)) {
		r.Name = name
		b.Name = name
	}
	if r.Code != code && owner != 0 && owner != local {
		p.offer(key+"/code", "地区代码", r.Code, code, "该代码已占用", false, true)
	} else if p.field(key+"/code", "地区代码", r.Code, code, r.Code == b.Code) {
		r.Code = code
		b.Code = code
	}
	if r != p.local.Regions[local] {
		p.fail(p.tx.UpdateRegion(p.ctx, r))
		p.meta.Links[mk] = b
	}
	p.deps = nil
	return r, dep, true
}
func (p *planner) planLine(l shared.AutomationLine, r domain.Region, dep string, v domain.PlanGroup) (domain.PlanGroup, bool) {
	k := ref("line", l.ID)
	if v.ID == 0 {
		if !p.q.has("lines") {
			p.offer(k, "缺少线路", "", l.Name, "需要同时选择线路", false, true)
			return v, false
		}
		if dep != "" {
			p.deps = []string{dep}
		}
		v = domain.PlanGroup{GoodsTypeID: p.local.Goods.ID, Name: l.Name, RegionID: r.ID, LineID: l.ID, Visible: true, Active: l.State == 1, CapacityRemaining: -1}
		if p.offer(k, "新增线路", "", r.Name+" / "+l.Name, "", true, false) {
			if e := p.tx.CreatePlanGroup(p.ctx, &v); e != nil {
				p.fail(e)
				return v, false
			}
			if !v.Active {
				p.fail(p.tx.UpdatePlanGroup(p.ctx, v))
			}
			p.meta.Links[ref("plan", v.ID)] = binding{ID: l.ID, Name: v.Name, Parent: r.ID}
		}
		p.deps = []string{k}
		return v, true
	}
	if !p.q.has("lines") || p.q.Mode == "new" {
		return v, true
	}
	mk := ref("plan", v.ID)
	b := p.meta.Links[mk]
	if b.ID != l.ID {
		b = binding{ID: l.ID, Name: l.Name, Parent: r.ID}
		if p.offer(k+"/track", "记录线路绑定", v.Name, title(l.Name, l.ID), "保留已有本地设置", true, false) {
			p.meta.Links[mk] = b
		}
	}
	if p.field(k+"/name", "线路名称", v.Name, l.Name, v.Name == b.Name) {
		v.Name = l.Name
		b.Name = l.Name
	}
	if v.RegionID != r.ID {
		if dep != "" {
			p.deps = []string{dep}
		}
		if p.field(k+"/parent", "线路归属", title(p.local.Regions[v.RegionID].Name, v.RegionID), title(r.Name, l.AreaID), v.RegionID == b.Parent) {
			v.RegionID = r.ID
			b.Parent = r.ID
		}
		p.deps = nil
	}
	if v != p.local.Lines[v.ID] {
		p.fail(p.tx.UpdatePlanGroup(p.ctx, v))
		p.meta.Links[mk] = b
	}
	if v.UpstreamPaused != (l.State != 1) {
		before, after := "可售", "暂停新购"
		if v.UpstreamPaused {
			before, after = after, before
		}
		if p.offer(k+"/sale", "上游销售状态", before, after, "本地启用和可见设置不变", true, false) {
			p.fail(p.tx.SetCatalogPause(p.ctx, v.ID, !v.UpstreamPaused))
		}
	}
	return v, true
}
