package repo

import (
	"fmt"
	"regexp"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// migrateGorm creates the schema for non-sqlite databases.
// The runtime repository uses database/sql with portable SQL, so column names must match the queries.
func migrateGorm(db *gorm.DB) error {
	models := []any{
		&userRow{},
		&captchaRow{},
		&verificationCodeRow{},
		&goodsTypeRow{},
		&regionRow{},
		&catalogReviewRow{},
		&planGroupRow{},
		&packageRow{},
		&systemImageRow{},
		&lineSystemImageRow{},
		&cartItemRow{},
		&orderRow{},
		&orderItemRow{},
		&vpsInstanceRow{},
		&orderEventRow{},
		&adminAuditLogRow{},
		&apiKeyRow{},
		&userAPIKeyRow{},
		&settingRow{},
		&settingListValueRow{},
		&scheduledTaskConfigRow{},
		&robotWebhookRow{},
		&smsTemplateRow{},
		&packageCapabilityRow{},
		&emailTemplateRow{},
		&orderPaymentRow{},
		&checkoutRow{},
		&exceptionRow{},
		&billingCycleRow{},
		&automationLogRow{},
		&provisionJobRow{},
		&resizeTaskRow{},
		&operationRow{},
		&integrationSyncLogRow{},
		&permissionGroupRow{},
		&permissionGroupPermissionRow{},
		&userTierGroupRow{},
		&userTierDiscountRuleRow{},
		&userTierAutoRuleRow{},
		&userTierMembershipRow{},
		&userTierPriceCacheRow{},
		&couponProductGroupRow{},
		&couponRow{},
		&couponRedemptionRow{},
		&passwordResetTokenRow{},
		&passwordResetTicketRow{},
		&permissionRow{},
		&cmsCategoryRow{},
		&cmsPostRow{},
		&cmsBlockRow{},
		&uploadRow{},
		&ticketRow{},
		&ticketMessageRow{},
		&ticketResourceRow{},
		&walletRow{},
		&walletTransactionRow{},
		&walletOrderRow{},
		&scheduledTaskRunRow{},
		&notificationRow{},
		&pushTokenRow{},
		&realnameVerificationRow{},
		&pluginInstallationRow{},
		&pluginPaymentMethodRow{},
		&probeNodeRow{},
		&probeEnrollTokenRow{},
		&probeStatusEventRow{},
		&probeLogSessionRow{},
	}
	if db.Dialector != nil && db.Dialector.Name() == "sqlite" && isLegacySQLiteFromMySQLDump(db) {
		if err := normalizeSQLiteBigIntPrimaryKeys(db); err != nil {
			return err
		}
		if err := createMissingTablesOnly(db, models); err != nil {
			return err
		}
		for model, fields := range map[any][]string{&goodsTypeRow{}: {"AutomationConfigCipher"}, &planGroupRow{}: {"UpstreamPaused"}, &packageRow{}: {"PriceSync", "PricePercent", "Quotas", "ProviderValues"}, &resizeTaskRow{}: {"HostID", "RequestID", "Controller", "UpstreamTaskID", "Attempts", "NextCheckAt", "LastError"}, &provisionJobRow{}: {"UpstreamTaskID", "RequestID", "Controller"}, &operationRow{}: {"RequestID", "Controller"}} {
			for _, field := range fields {
				if !db.Migrator().HasColumn(model, field) {
					if err := db.Migrator().AddColumn(model, field); err != nil {
						return err
					}
				}
			}
		}
		if !db.Migrator().HasColumn(&vpsInstanceRow{}, "ReminderFor") {
			if err := db.Migrator().AddColumn(&vpsInstanceRow{}, "ReminderFor"); err != nil {
				return err
			}
		}
	} else {
		if err := db.AutoMigrate(models...); err != nil {
			return err
		}
	}
	if db.Dialector != nil && db.Dialector.Name() == "mysql" {
		if err := fixMySQLPartialUniqueIndexes(db); err != nil {
			return err
		}
		if err := fixMySQLTextColumns(db); err != nil {
			return err
		}
	}
	if err := migrateGoodsConnections(db); err != nil {
		return err
	}
	if err := repairTimestampNulls(db, models); err != nil {
		return err
	}
	return nil
}

func isLegacySQLiteFromMySQLDump(db *gorm.DB) bool {
	var ddl string
	if err := db.Raw("SELECT sql FROM sqlite_master WHERE type='table' AND name='users'").Scan(&ddl).Error; err != nil {
		return false
	}
	ddl = strings.ToLower(strings.TrimSpace(ddl))
	return strings.Contains(ddl, "bigint(20)")
}

func normalizeSQLiteBigIntPrimaryKeys(db *gorm.DB) error {
	type tableDDL struct {
		Name string
		SQL  string
	}
	var tables []tableDDL
	if err := db.Raw("SELECT name, sql FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'").Scan(&tables).Error; err != nil {
		return err
	}
	pkLineRE := regexp.MustCompile(`(?mi)^\s*PRIMARY KEY\s*\("id"\)\s*,?\s*$`)
	trailingCommaRE := regexp.MustCompile(`,\s*\)`)
	for _, t := range tables {
		ddl := strings.TrimSpace(t.SQL)
		lower := strings.ToLower(ddl)
		if !strings.Contains(lower, `"id" bigint(20)`) || !strings.Contains(lower, `primary key ("id")`) {
			continue
		}
		tmpName := t.Name + "__norm"
		newDDL := strings.Replace(ddl, fmt.Sprintf(`CREATE TABLE "%s"`, t.Name), fmt.Sprintf(`CREATE TABLE "%s"`, tmpName), 1)
		newDDL = strings.Replace(newDDL, `"id" bigint(20) NOT NULL ,`, `"id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,`, 1)
		newDDL = strings.Replace(newDDL, `"id" bigint(20) NOT NULL,`, `"id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,`, 1)
		newDDL = pkLineRE.ReplaceAllString(newDDL, "")
		newDDL = trailingCommaRE.ReplaceAllString(newDDL, "\n)")

		type colRow struct {
			Name string `gorm:"column:name"`
		}
		var cols []colRow
		if err := db.Raw(fmt.Sprintf(`PRAGMA table_info("%s")`, t.Name)).Scan(&cols).Error; err != nil {
			return err
		}
		if len(cols) == 0 {
			continue
		}
		colNames := make([]string, 0, len(cols))
		for _, c := range cols {
			colNames = append(colNames, fmt.Sprintf(`"%s"`, c.Name))
		}
		colList := strings.Join(colNames, ", ")

		tx := db.Begin()
		if tx.Error != nil {
			return tx.Error
		}
		if err := tx.Exec("PRAGMA foreign_keys = OFF").Error; err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Exec(newDDL).Error; err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Exec(fmt.Sprintf(`INSERT INTO "%s" (%s) SELECT %s FROM "%s"`, tmpName, colList, colList, t.Name)).Error; err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Exec(fmt.Sprintf(`DROP TABLE "%s"`, t.Name)).Error; err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Exec(fmt.Sprintf(`ALTER TABLE "%s" RENAME TO "%s"`, tmpName, t.Name)).Error; err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Exec("PRAGMA foreign_keys = ON").Error; err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit().Error; err != nil {
			return err
		}
	}
	return nil
}

func createMissingTablesOnly(db *gorm.DB, models []any) error {
	for _, model := range models {
		if db.Migrator().HasTable(model) {
			continue
		}
		if err := db.AutoMigrate(model); err != nil {
			return err
		}
	}
	return nil
}

func repairTimestampNulls(db *gorm.DB, models []any) error {
	for _, model := range models {
		if db.Migrator().HasColumn(model, "created_at") {
			if err := db.Model(model).
				Where("created_at IS NULL").
				Update("created_at", clause.Expr{SQL: "CURRENT_TIMESTAMP"}).Error; err != nil {
				return err
			}
		}
		if db.Migrator().HasColumn(model, "updated_at") {
			if err := db.Model(model).
				Where("updated_at IS NULL").
				Update("updated_at", clause.Expr{SQL: "CURRENT_TIMESTAMP"}).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

// MySQL does not support partial unique indexes. We keep the same index names but make them non-unique.
func fixMySQLPartialUniqueIndexes(db *gorm.DB) error {
	if db.Migrator().HasIndex(&goodsTypeRow{}, "idx_goods_types_code_unique") {
		if err := db.Exec("DROP INDEX idx_goods_types_code_unique ON goods_types").Error; err != nil {
			return err
		}
	}
	if err := db.Exec("CREATE INDEX idx_goods_types_code_unique ON goods_types(code)").Error; err != nil {
		return err
	}

	if db.Migrator().HasIndex(&planGroupRow{}, "idx_plan_groups_gt_line_unique") {
		if err := db.Exec("DROP INDEX idx_plan_groups_gt_line_unique ON plan_groups").Error; err != nil {
			return err
		}
	}
	if err := db.Exec("CREATE INDEX idx_plan_groups_gt_line_unique ON plan_groups(goods_type_id, line_id)").Error; err != nil {
		return err
	}

	if db.Migrator().HasIndex(&packageRow{}, "idx_packages_gt_product_unique") {
		if err := db.Exec("DROP INDEX idx_packages_gt_product_unique ON packages").Error; err != nil {
			return err
		}
	}
	if err := db.Exec("CREATE INDEX idx_packages_gt_product_unique ON packages(goods_type_id, plan_group_id, product_id)").Error; err != nil {
		return err
	}

	if db.Migrator().HasIndex(&packageRow{}, "idx_packages_gt_integration_unique") {
		if err := db.Exec("DROP INDEX idx_packages_gt_integration_unique ON packages").Error; err != nil {
			return err
		}
	}
	if db.Migrator().HasIndex(&packageRow{}, "idx_packages_integration") {
		if err := db.Exec("DROP INDEX idx_packages_integration ON packages").Error; err != nil {
			return err
		}
	}
	if err := db.Exec("CREATE INDEX idx_packages_integration ON packages(integration_package_id)").Error; err != nil {
		return err
	}

	return nil
}

func fixMySQLTextColumns(db *gorm.DB) error {
	stmts := []string{
		"ALTER TABLE cms_blocks MODIFY COLUMN content_json LONGTEXT NOT NULL",
		"ALTER TABLE cms_blocks MODIFY COLUMN custom_html LONGTEXT NOT NULL",
		"ALTER TABLE cms_posts MODIFY COLUMN content_html LONGTEXT NOT NULL",
		"ALTER TABLE user_tier_auto_rules MODIFY COLUMN conditions_json LONGTEXT NOT NULL",
	}
	for _, stmt := range stmts {
		if err := db.Exec(stmt).Error; err != nil {
			return err
		}
	}
	return nil
}

// Only pre-migration rows have a NULL cipher. Move their encrypted credentials
// without decrypting them or touching unbound installations or other categories.
func migrateGoodsConnections(db *gorm.DB) error {
	if err := db.Transaction(func(tx *gorm.DB) error {
		var rows []goodsTypeRow
		if err := tx.Where("automation_config_cipher IS NULL").Find(&rows).Error; err != nil {
			return err
		}
		moved := make(map[int64]string)
		for _, row := range rows {
			var p pluginInstallationRow
			if err := tx.Where("category = ? AND plugin_id = ? AND instance_id = ?", "automation", row.AutomationPluginID, row.AutomationInstanceID).Limit(1).Find(&p).Error; err != nil {
				return err
			}
			res := tx.Model(&goodsTypeRow{}).Where("id = ? AND automation_config_cipher IS NULL", row.ID).UpdateColumn("automation_config_cipher", p.ConfigCipher)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 1 && p.ConfigCipher != "" {
				moved[p.ID] = p.ConfigCipher
			}
		}
		// Some imported databases do not have the old uniqueness constraint.
		// Copy all references before clearing a shared legacy connection.
		for id, cipher := range moved {
			if err := tx.Model(&pluginInstallationRow{}).Where("id = ? AND config_cipher = ?", id, cipher).UpdateColumn("config_cipher", "").Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	const oldIndex = "idx_goods_types_automation_unique"
	if db.Migrator().HasIndex(&goodsTypeRow{}, oldIndex) {
		return db.Migrator().DropIndex(&goodsTypeRow{}, oldIndex)
	}
	return nil
}
