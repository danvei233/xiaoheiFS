package plugins

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"xiaoheiplay/internal/pkg/plugintrust"
)

var safeID = regexp.MustCompile("^[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,119}$")

type LaunchPolicy func(dir string) error

// SetLaunchPolicy is called once before bootstrap. Both configuration probes
// and the long-running plugin go through the same verification boundary.
func (m *Manager) SetLaunchPolicy(check LaunchPolicy) { m.runtime.policy = check }
func (r *Runtime) command(dir string, entry EntryInfo) (*exec.Cmd, error) {
	if !safeID.MatchString(filepath.Base(dir)) || !safeID.MatchString(filepath.Base(filepath.Dir(dir))) {
		return nil, fmt.Errorf("非法插件目录")
	}
	for _, p := range []string{dir, filepath.Dir(dir)} {
		info, e := os.Lstat(p)
		if e != nil || !info.IsDir() {
			return nil, fmt.Errorf("插件目录不能是链接")
		}
	}
	if r.policy != nil {
		if e := r.policy(dir); e != nil {
			return nil, e
		}
	} else if s, e := plugintrust.Verify(dir, nil); e != nil || s != "official" {
		return nil, fmt.Errorf("插件未通过官方签名验证")
	}
	f, e := filepath.Abs(entry.EntryPath)
	if e != nil {
		return nil, e
	}
	cmd := exec.Command(f)
	cmd.Dir = dir
	for _, k := range []string{"SYSTEMROOT", "WINDIR", "TEMP", "TMP", "TMPDIR", "LANG", "LC_ALL", "TZ", "SSL_CERT_FILE", "SSL_CERT_DIR"} {
		if v, ok := os.LookupEnv(k); ok {
			cmd.Env = append(cmd.Env, k+"="+v)
		}
	}
	return cmd, nil
}
