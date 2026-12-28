package automation

import (
	"testing"
	"time"
)

func TestFinanceTimeout(t *testing.T) {
	for _, id := range []string{"mofang_openapi", "mofang_cloud", "lightboat"} {
		c := NewPluginInstanceClient(nil, id, "default", nil, nil)
		for _, op := range []string{"Shutdown", "GetInstance", "DeletePortMapping", "Rebuild", "ListPortMappings", "QueryTask", "ListInstancesSimple"} {
			ctx, cancel := c.withTimeout(t.Context(), "automation."+op)
			deadline, ok := ctx.Deadline()
			cancel()
			if !ok || (time.Until(deadline) > time.Minute) != (id != "lightboat") {
				t.Errorf("unexpected deadline for %s %s", id, op)
			}
		}
	}
}
