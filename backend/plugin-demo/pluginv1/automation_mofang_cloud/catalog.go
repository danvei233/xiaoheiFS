package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"strings"
	p "xiaoheiplay/plugin/v1"
)

// Same wire format as upstream.connector. Only this provider can verify
// pre-namespace IDs against both the live area inventory and image names.
const catalogSpan int64 = 10_000_000_000

func (c *client) encodeID(raw int64) (int64, error) {
	if raw < 1 || raw >= catalogSpan {
		return 0, fmt.Errorf("魔方云返回的目录编号超出范围")
	}
	return c.cfg.Namespace*catalogSpan + raw, nil
}

func (c *client) decodeID(id int64, kind string, allowRaw bool) (int64, bool, error) {
	if id == 0 {
		return 0, false, nil
	}
	if id > 0 && id < catalogSpan && allowRaw && c.cfg.Namespace > 0 {
		return id, true, nil
	}
	if id < 0 || id/catalogSpan != c.cfg.Namespace || id%catalogSpan == 0 {
		return 0, false, fmt.Errorf("%s编号 %d 不属于当前目录（编号空间 %d），请核对商品类型与同步关联", kind, id, c.cfg.Namespace)
	}
	return id % catalogSpan, false, nil
}

func (c *client) checkArea(ctx context.Context, line int64) error {
	rows, e := c.areas(ctx)
	if e != nil {
		return e
	}
	for _, a := range rows.Items {
		if a.Id == line && a.State == 1 {
			return nil
		}
	}
	return fmt.Errorf("魔方云线路 %d 不存在、已停用或没有可用节点", line)
}

func (c *client) createIDs(ctx context.Context, r *p.CreateInstanceRequest) (int64, *p.AutomationImage, error) {
	legacy := c.cfg.Mode == "legacy"
	line, oldLine, err := c.decodeID(r.LineId, "线路", legacy)
	if err != nil {
		return 0, nil, err
	}
	image, oldImage, err := c.decodeID(r.ImageId, "镜像", legacy)
	if err != nil {
		return 0, nil, err
	}
	if line == 0 || r.Password == "" || !legacy && line != c.cfg.Group {
		return 0, nil, fmt.Errorf("开通线路或密码无效")
	}
	if oldLine || oldImage {
		if err := c.checkArea(ctx, line); err != nil {
			return 0, nil, err
		}
	}
	if oldImage {
		list, err := c.images(ctx, line)
		if err != nil {
			return 0, nil, err
		}
		for _, img := range list.Items {
			if img.Id == image && strings.EqualFold(strings.TrimSpace(r.Os), strings.TrimSpace(img.Name)) {
				return line, img, nil
			}
		}
		return 0, nil, fmt.Errorf("历史镜像编号 %d 与魔方云启用镜像名称不匹配，请重新关联该线路的系统镜像", image)
	}
	selected, err := c.resolveImage(ctx, line, image, r.Os)
	return line, selected, err
}

// A fresh network avoids sharing an upstream client's VPC between unrelated tenants.
func (cfg config) network(d object, r *p.CreateInstanceRequest) error {
	if cfg.Network == "nat" {
		if r.PortNum < 0 {
			return fmt.Errorf("NAT 端口数量不可为负")
		}
		networkID := make([]byte, 5)
		if _, err := rand.Read(networkID); err != nil {
			return err
		}
		d["network_type"] = "vpc"
		d["vpc"] = 0
		d["vpc_name"] = fmt.Sprintf("VPC-%x", networkID)
		d["ip_num"] = 0
		d["nat_acl_limit"] = r.PortNum
		return nil
	}
	if cfg.Network == "public" {
		d["network_type"] = "normal"
	}
	d["ip_num"] = cfg.IPCount
	if cfg.IPGroup > 0 {
		d["ip_group"] = cfg.IPGroup
	}
	return nil
}

// Local storage ID 0 repeats across nodes. Compare the node/storage pair.
// Older controllers may omit the inventory extension altogether.
func availableInArea(data, img object, line int64) bool {
	areas, hasAreas := data["area"].([]any)
	info, hasInfo := img["info"].([]any)
	if line == 0 || !hasAreas || !hasInfo {
		return true
	}
	for _, v := range areas {
		a, _ := v.(object)
		if number(a, "id") != line {
			continue
		}
		stores, _ := a["store"].([]any)
		for _, st := range stores {
			store, _ := st.(object)
			for _, row := range info {
				src, _ := row.(object)
				if number(src, "status") != 1 || field(store, "store_id") == "" || field(src, "store_id") != field(store, "store_id") {
					continue
				}
				if number(store, "store_id") > 0 || number(store, "node_id") > 0 && number(src, "node_id") == number(store, "node_id") {
					return true
				}
			}
		}
	}
	return false
}
