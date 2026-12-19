package shared_test

import (
	"strings"
	"testing"

	"xiaoheiplay/internal/app/shared"
)

func TestDefaultEmailTemplates(t *testing.T) {
	values := map[string]any{
		"site_name": "云享互联", "user": map[string]string{"username": "<user>"},
		"order": map[string]string{"no": "ORD001"}, "vps": map[string]string{"name": "<vm>", "expire_at": "2027-01-01"},
		"old_email": "old@example.com", "new_email": "new@example.com", "code": "012345", "token": "testtoken",
		"time": "12:30", "city": "北京", "ip": "192.0.2.1",
	}
	seen := map[string]bool{}
	for _, tmpl := range shared.DefaultEmailTemplates() {
		body := shared.RenderTemplate(tmpl.Body, values, true)
		subject := shared.RenderTemplate(tmpl.Subject, values, false)
		if seen[tmpl.Name] || !strings.Contains(subject, "云享互联") || !strings.Contains(body, "云享互联") || strings.Contains(body+subject, "{{") || strings.Contains(body, "<user>") || strings.Contains(body, "<vm>") || strings.Contains(body, "<no value>") {
			t.Errorf("invalid default %s", tmpl.Name)
		}
		if strings.HasSuffix(tmpl.Name, "verify_code") && !strings.Contains(body, "012345") {
			t.Errorf("missing code in %s", tmpl.Name)
		}
		seen[tmpl.Name] = true
	}
	if len(seen) != 10 {
		t.Fatalf("got %d templates", len(seen))
	}
}
