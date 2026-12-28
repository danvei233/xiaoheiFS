package shared

import (
	"context"
	"encoding/json"
	"github.com/rs/zerolog/log"
	"time"
	"xiaoheiplay/internal/domain"
)

// PluginEvent routes background lifecycle events to the same audit stream as admin actions.
// Only caller-defined summaries and identifiers belong here, never raw plugin output.
func PluginEvent(repo any, event, target, message string) {
	log.Info().Str("event", event).Str("plugin", target).Msg(message)
	if audit, ok := repo.(interface {
		AddAuditLog(context.Context, domain.AdminAuditLog) error
	}); ok {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		detail, _ := json.Marshal(map[string]string{"message": message})
		if e := audit.AddAuditLog(ctx, domain.AdminAuditLog{Action: "plugin." + event, TargetType: "plugin", TargetID: target, DetailJSON: string(detail)}); e != nil {
			log.Error().Str("event", event).Msg("插件审计写入失败")
		}
	}
}
