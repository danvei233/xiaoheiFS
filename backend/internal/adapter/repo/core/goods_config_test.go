package repo_test

import (
	"context"
	"path/filepath"
	"testing"
	repo "xiaoheiplay/internal/adapter/repo/core"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/pkg/config"
	"xiaoheiplay/internal/pkg/db"
)

func TestGoodsConfigMigration(t *testing.T) {
	conn, err := db.Open(config.Config{DBType: "sqlite", DBPath: filepath.Join(t.TempDir(), "goods.db")})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.SQL.Close()
	g := conn.Gorm
	if err = repo.Migrate(g); err != nil {
		t.Fatal(err)
	}
	r := repo.NewGormRepo(g)
	ctx := context.Background()
	old := domain.PluginInstallation{Category: "automation", PluginID: "lightboat", InstanceID: "default", ConfigCipher: "old-cipher", Enabled: true}
	if err = r.UpsertPluginInstallation(ctx, &old); err != nil {
		t.Fatal(err)
	}
	a := domain.GoodsType{Name: "A", Code: "a", AutomationCategory: "automation", AutomationPluginID: "lightboat", AutomationInstanceID: "default"}
	if err = r.CreateGoodsType(ctx, &a); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"ALTER TABLE goods_types DROP COLUMN automation_config_cipher", "CREATE UNIQUE INDEX idx_goods_types_automation_unique ON goods_types(automation_category, automation_plugin_id, automation_instance_id)"} {
		if err = g.Exec(q).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err = repo.Migrate(g); err != nil {
		t.Fatal(err)
	}
	b := domain.GoodsType{Name: "B", Code: "b", AutomationCategory: "automation", AutomationPluginID: "lightboat", AutomationInstanceID: "default", AutomationConfigCipher: "new-cipher"}
	if err = r.CreateGoodsType(ctx, &b); err != nil {
		t.Fatal(err)
	}
	if err = repo.Migrate(g); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[int64]string{a.ID: "old-cipher", b.ID: "new-cipher"} {
		gt, e := r.GetGoodsType(ctx, id)
		if e != nil || gt.Active || gt.AutomationConfigCipher != want {
			t.Fatalf("migration for %d: %v", id, e)
		}
	}
	p, e := r.GetPluginInstallation(ctx, "automation", "lightboat", "default")
	if e != nil || p.ConfigCipher != "" || !p.Enabled {
		t.Fatal("binding not migrated")
	}
}
