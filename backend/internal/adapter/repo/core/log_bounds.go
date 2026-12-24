package repo

import (
	"encoding/json"
	"fmt"
	"sync/atomic"
	"unicode/utf8"

	"gorm.io/gorm"
)

// Cap both the payload and number of entries. Age-based cleanup alone cannot
// contain a burst from a failing upstream. Never prune payments or order events.
const (
	logBatch      = 128
	technicalRows = 8192
	auditRows     = 20000
)

type logBudget struct {
	writes atomic.Uint64
	keep   int
}

var (
	automationBudget = logBudget{keep: technicalRows}
	syncBudget       = logBudget{keep: technicalRows}
	taskBudget       = logBudget{keep: technicalRows}
	eventBudget      = logBudget{keep: technicalRows}
	sessionBudget    = logBudget{keep: technicalRows}
	auditBudget      = logBudget{keep: auditRows}
)

func insertLog[T any](b *logBudget, db *gorm.DB, row *T) error {
	if err := db.Create(row).Error; err != nil {
		return err
	}
	// Check on first write and every batch, independent of sequence gaps.
	if (b.writes.Add(1)-1)%logBatch != 0 {
		return nil
	}
	return trimLogs(db, new(T), b.keep)
}

func trimLogs(db *gorm.DB, model any, keep int) error {
	var cutoff []int64
	if err := db.Model(model).Order("id DESC").Offset(keep).Limit(1).Pluck("id", &cutoff).Error; err != nil {
		return err
	}
	if len(cutoff) == 0 {
		return nil
	}
	// Bound work per write on a large pre-existing database.
	var ids []int64
	if err := db.Model(model).Where("id <= ?", cutoff[0]).Order("id").Limit(4*logBatch).Pluck("id", &ids).Error; err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}
	return db.Where("id IN ?", ids).Delete(model).Error
}

func logText(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	n := limit - len("…")
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n] + "…"
}

func logJSON(s string) string {
	if len(s) <= 4096 {
		return s
	}
	// Do not retain incomplete JSON or the start of a large untrusted body.
	data, _ := json.Marshal(map[string]any{"truncated": true, "bytes": len(s), "message": fmt.Sprintf("内容过长，已省略（%d 字节）", len(s))})
	return string(data)
}
