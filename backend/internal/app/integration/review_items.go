package integration

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"xiaoheiplay/internal/app/ports"
	shared "xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
)

func quote(v int64) string { return fmt.Sprintf("¥%d.%02d", v/100, v%100) }
func specs(v domain.Package) string {
	s := fmt.Sprintf("%d 核 / %d GB / %d GB 盘 / %d Mbps / %d 端口", v.Cores, v.MemoryGB, v.DiskGB, v.BandwidthMB, v.PortNum)
	if q := v.Quotas; q != nil {
		add := func(label string, n *int32) {
			if n != nil {
				s += fmt.Sprintf(" / %s %d", label, *n)
			}
		}
		add("快照", q.Snapshot)
		add("备份", q.Backups)
		add("IP", q.IPCount)
		add("域名", q.DomainCount)
		add("NAT", q.IsNAT)
		if q.TrafficGB != nil {
			s += fmt.Sprintf(" / 流量 %d GB", *q.TrafficGB)
		}
	}
	return s
}
func setSpecs(v *domain.Package, t shared.AutomationProduct) {
	if t.CPU > 0 {
		v.Cores = t.CPU
	}
	if t.MemoryGB > 0 {
		v.MemoryGB = t.MemoryGB
	}
	if t.DiskGB > 0 {
		v.DiskGB = t.DiskGB
	}
	if t.Bandwidth > 0 {
		v.BandwidthMB = t.Bandwidth
	}
	if t.PortNum > 0 || t.Quotas != nil && t.Quotas.PortSpecified {
		v.PortNum = t.PortNum
	}
	if t.Quotas != nil {
		v.Quotas = t.Quotas
	}
}
func (p *planner) planProducts(l int64, plan domain.PlanGroup) {
	items := map[int64]domain.Package{}
	for _, v := range p.local.Products {
		if v.PlanGroupID != plan.ID {
			continue
		}
		id := v.IntegrationPackageID
		if id <= 0 {
			id = v.ProductID
		}
		if id <= 0 {
			continue
		}
		if items[id].ID != 0 {
			p.err = domain.ErrCatalogUnavailable
			return
		}
		items[id] = v
	}
	for _, t := range p.up.Products[l] {
		key := ref("line", l) + "/" + ref("product", t.ID)
		p.product = title(t.Name, t.ID)
		v := items[t.ID]
		delete(items, t.ID)
		if t.Price <= 0 || strings.TrimSpace(t.Name) == "" {
			p.offer(key, "跳过商品", "", quote(t.Price), "零价、无报价或缺少名称，不导入也不覆盖", false, true)
			continue
		}
		if v.ID == 0 {
			if !p.q.has("products") {
				continue
			}
			active := p.local.Goods.AutomationPluginID != "mofang_openapi" || t.CPU > 0 && t.MemoryGB > 0 && t.DiskGB > 0 && t.Bandwidth > 0
			v = domain.Package{GoodsTypeID: p.local.Goods.ID, PlanGroupID: plan.ID, IntegrationPackageID: t.ID, ProductID: t.ID, Name: t.Name, Active: active, Visible: active, Monthly: t.Price, CapacityRemaining: t.CapacityRemaining, PortNum: 30}
			setSpecs(&v, t)
			note := "初始月费采用上游报价"
			if !active {
				note = "规格缺失，作为隐藏草稿导入"
			}
			if p.offer(key, "新增套餐", "", specs(v)+" · "+quote(t.Price), note, true, false) {
				if e := p.tx.CreatePackage(p.ctx, &v); e != nil {
					p.fail(e)
					return
				}
				p.meta.Links[ref("pkg", v.ID)] = binding{ID: t.ID, Parent: plan.ID, Name: t.Name}
			}
			continue
		}
		if p.q.Mode == "new" {
			continue
		}
		old := v
		if p.q.has("products") {
			mk := ref("pkg", v.ID)
			b := p.meta.Links[mk]
			if b.ID != t.ID || b.Parent != plan.ID {
				b = binding{ID: t.ID, Name: t.Name, Parent: plan.ID}
				if p.offer(key+"/track", "记录套餐绑定", v.Name, p.product, "保留本地设置", true, false) {
					p.meta.Links[mk] = b
				}
			}
			if p.field(key+"/name", "套餐名称", v.Name, t.Name, v.Name == b.Name) {
				v.Name = t.Name
				b.Name = t.Name
				p.meta.Links[mk] = b
			}
			next := v
			setSpecs(&next, t)
			if !reflect.DeepEqual(v, next) && p.offer(key+"/spec", "套餐规格", specs(v), specs(next), "核对后手动勾选，现有实例不变", false, false) {
				v = next
			}
		}
		if p.q.has("prices") {
			price := syncedPrice(v, t.Price)
			if price != v.Monthly && p.offer(key+"/price", "月费", quote(v.Monthly), quote(price), "按本地跟价规则计算", true, false) {
				v.Monthly = price
			}
			if v.PriceSync != "follow" && v.PriceSync != "floor" && t.Price != v.Monthly {
				p.offer(key+"/keep", "保留本地售价", quote(v.Monthly), "报价 "+quote(t.Price), "未启用跟价", false, true)
			}
		}
		if p.q.has("stock") && v.CapacityRemaining != t.CapacityRemaining && t.CapacityRemaining >= 0 && p.offer(key+"/stock", "库存", fmt.Sprint(v.CapacityRemaining), fmt.Sprint(t.CapacityRemaining), "", true, false) {
			v.CapacityRemaining = t.CapacityRemaining
		}
		if !reflect.DeepEqual(old, v) {
			p.fail(p.tx.UpdatePackage(p.ctx, v))
			if !reflect.DeepEqual(old.Quotas, v.Quotas) {
				p.fail(p.tx.SetCatalogQuotas(p.ctx, v.ID, v.Quotas))
			}
		}
	}
	if p.q.has("products") && p.q.Mode != "new" {
		for _, id := range slices.Sorted(maps.Keys(items)) {
			p.product = title(items[id].Name, id)
			p.offer(ref("line", l)+"/"+ref("missing", id), "未返回套餐", items[id].Name, "保留", "上游可能隐藏了未定价商品", false, true)
		}
	}
}
func (p *planner) planImages(l int64) {
	k := ref("line", l) + "/images"
	if _, ok := p.up.Images[l]; !ok {
		p.offer(k, "镜像读取失败", "", "", "已跳过该线路的镜像，请检查插件后重试", false, true)
		return
	}
	if p.local.Shared[l] {
		p.offer(k, "镜像冲突", "", "", "其他商品类型使用相同线路编号，跳过共享关联", false, true)
		return
	}
	links := slices.Clone(p.local.Links[l])
	changed := false
	seen := map[int64]bool{}
	for _, v := range p.up.Images[l] {
		seen[v.ImageID] = true
		img := p.images[v.ImageID]
		if img.ID != 0 && slices.Contains(links, img.ID) {
			continue
		}
		if img.ID != 0 && img.Name != v.Name {
			p.offer(k+ref("/conflict", v.ImageID), "镜像编号冲突", img.Name, v.Name, "全局镜像名称不同，请先核对", false, true)
			continue
		}
		if p.offer(k+ref("/add", v.ImageID), "关联镜像", "", title(v.Name, v.ImageID), "", true, false) {
			if img.ID == 0 {
				img = domain.SystemImage{ImageID: v.ImageID, Name: v.Name, Type: normalizeImageType(v.Type), Enabled: true}
				if e := p.tx.CreateSystemImage(p.ctx, &img); e != nil {
					p.fail(e)
					return
				}
				p.images[v.ImageID] = img
			}
			links = append(links, img.ID)
			changed = true
		}
	}
	if len(seen) > 0 && p.q.Mode != "new" {
		for _, id := range p.local.Links[l] {
			img := p.local.Images[id]
			if !seen[img.ImageID] && p.offer(k+ref("/remove", id), "解除镜像关联", title(img.Name, img.ImageID), "", "只解除当前线路关联，不删除镜像", false, false) {
				links = slices.DeleteFunc(links, func(v int64) bool { return v == id })
				changed = true
			}
		}
	}
	if changed {
		p.fail(p.tx.SetLineSystemImages(p.ctx, l, links))
	}
}

// Keep new IDs as disabled drafts: an order may already reference them.
func restoreCatalog(ctx context.Context, r ports.CatalogReviewStore, now, old snapshot) error {
	for id, v := range now.Products {
		was, ok := old.Products[id]
		if !ok {
			was = v
			was.Active = false
			was.Visible = false
		}
		if reflect.DeepEqual(v, was) {
			continue
		}
		if err := r.UpdatePackage(ctx, was); err != nil {
			return err
		}
		if err := r.SetCatalogQuotas(ctx, id, was.Quotas); err != nil {
			return err
		}
	}
	for id, v := range now.Lines {
		was, ok := old.Lines[id]
		if !ok {
			was = v
			was.Active = false
			was.Visible = false
			was.UpstreamPaused = true
		}
		if v == was {
			continue
		}
		if err := r.UpdatePlanGroup(ctx, was); err != nil {
			return err
		}
		if err := r.SetCatalogPause(ctx, id, was.UpstreamPaused); err != nil {
			return err
		}
	}
	for id, v := range now.Regions {
		was, ok := old.Regions[id]
		if !ok {
			was = v
			was.Active = false
		}
		if was != v {
			if err := r.UpdateRegion(ctx, was); err != nil {
				return err
			}
		}
	}
	links := maps.Clone(now.Links)
	maps.Copy(links, old.Links)
	for l := range links {
		if !slices.Equal(now.Links[l], old.Links[l]) {
			if err := r.SetLineSystemImages(ctx, l, old.Links[l]); err != nil {
				return err
			}
		}
	}
	return nil
}
