package main

import (
	"regexp"
	"strings"
)

var shortWindowsName = regexp.MustCompile(`^win($|[- _0-9])`)

// Legacy uses image group 1 for Windows even if the image has a custom label.
// DCIMS has its own numbering, so never interpret its IDs using this rule.
func isWindowsImage(row object, name string, legacy bool) bool {
	group, _ := row["group"].(object)
	if legacy && number(row, "image_group_id") == 1 {
		return true
	}
	for _, label := range []string{field(group, "name"), field(row, "os_type", "os_family"), name} {
		s := strings.ToLower(strings.TrimSpace(label))
		if strings.Contains(s, "windows") || shortWindowsName.MatchString(s) {
			return true
		}
	}
	return false
}

func customPort(port int) bool {
	return port > 0 && port <= 65535 && port != 22 && port != 3389
}

func loginPort(os string, configured int) int {
	if customPort(configured) {
		return configured
	}
	if os == "windows" {
		return 3389
	}
	return 22
}

func (cfg config) instanceLoginPort(h object) int {
	current := int(number(h, "port"))
	if customPort(current) {
		return current
	}
	if current <= 0 || current > 65535 {
		current = cfg.Port
	}
	if customPort(current) {
		return current
	}
	name := field(h, "operate_system", "os_name")
	if isWindowsImage(h, name, true) {
		return 3389
	}
	if name != "" || number(h, "image_group_id") > 0 {
		return 22
	}
	// Some older panels don't identify the running OS.
	return current
}
