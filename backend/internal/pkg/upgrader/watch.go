// Package upgrader owns the on-disk transaction. A copy of the running
// executable monitors restarts without opening the application database.
package upgrader

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/creativeprojects/go-selfupdate/update"
	"github.com/gofrs/flock"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/pkg/release"
)

const Flag = "--xh-watch-update"
const HealthPath = "/api/v1/system/build-health"

var safeUnit = regexp.MustCompile("^[a-zA-Z0-9_][a-zA-Z0-9_.@-]{0,125}$")

type Job struct {
	ID, From, To, State, Source, Error string
	Started                            time.Time
	Admin                              int64
	Rollback                           bool
}
type plan struct {
	Job                                        Job
	Name, OldSHA, NewSHA, Address, Unit, Epoch string
	PID                                        int
}

func Dir(exe string) string    { return filepath.Join(filepath.Dir(exe), ".xh-updates") }
func regular(path string) bool { st, e := os.Lstat(path); return e == nil && st.Mode().IsRegular() }
func Ensure(dir string) error {
	if e := os.Mkdir(dir, 0700); e != nil && !os.IsExist(e) {
		return e
	}
	info, e := os.Lstat(dir)
	if e != nil || !info.IsDir() || runtime.GOOS != "windows" && info.Mode().Perm()&0022 != 0 {
		return domain.ErrUpdateBlocked
	}
	return nil
}
func Write(path string, value any) error {
	data, e := json.Marshal(value)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".write-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(data); e == nil {
		e = f.Sync()
	}
	if err := f.Close(); err != nil {
		return err
	}
	if e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}
func Read(path string, v any) error {
	if !regular(path) {
		return domain.ErrUpdateBlocked
	}
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	return json.NewDecoder(io.LimitReader(f, 65536)).Decode(v)
}
func hash(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }
func binary(path string) ([]byte, error) {
	if !regular(path) {
		return nil, domain.ErrUpdateBlocked
	}
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, release.MaxBinary+1))
	if e != nil || len(b) == 0 || len(b) > release.MaxBinary {
		return nil, domain.ErrUpdateBlocked
	}
	return b, nil
}
func Apply(target, save string, b []byte, digest string) error {
	if !regular(target) || len(b) == 0 {
		return domain.ErrUpdateBlocked
	}
	checksum, e := hex.DecodeString(digest)
	if e != nil || len(checksum) != sha256.Size {
		return domain.ErrUpdateSignature
	}
	temp := filepath.Join(filepath.Dir(target), "."+filepath.Base(target)+".new")
	for _, path := range []string{temp, save} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			return domain.ErrUpdateBlocked
		}
	}
	err := update.Apply(bytes.NewReader(b), update.Options{TargetPath: target, OldSavePath: save, Checksum: checksum, TargetMode: 0755})
	if err == nil {
		return nil
	}
	// Apply may leave a staging file after a failed write/rename. We checked it
	// didn't exist before starting this transaction under the installer lock.
	if regular(temp) {
		_ = os.Remove(temp)
	}
	if update.RollbackError(err) != nil {
		// A failed second rename must never replace an unexpected new target.
		if _, statErr := os.Lstat(target); os.IsNotExist(statErr) && regular(save) {
			if restoreErr := os.Rename(save, target); restoreErr == nil {
				return err
			}
		}
		return fmt.Errorf("%w: 无法恢复旧程序，请从任务目录检查备份", domain.ErrUpdateRestart)
	}
	return err
}
func unit() string {
	if runtime.GOOS == "windows" {
		return os.Getenv("XH_WINDOWS_SERVICE")
	}
	return os.Getenv("XH_SYSTEMD_UNIT")
}
func Blocked(exe string) string {
	if _, e := os.Stat("/.dockerenv"); e == nil {
		return "容器部署请拉取新镜像并重建容器，保留原数据卷"
	}
	if _, e := os.Stat("/run/.containerenv"); e == nil || os.Getenv("KUBERNETES_SERVICE_HOST") != "" || os.Getenv("container") != "" {
		return "请通过容器平台更新镜像并保留原数据卷"
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" {
		return "当前系统请手动更新"
	}
	if unit() != "" && !safeUnit.MatchString(unit()) {
		return "服务名称配置无效"
	}
	if runtime.GOOS == "linux" && os.Getenv("INVOCATION_ID") != "" && unit() == "" {
		return "请在服务中设置 XH_SYSTEMD_UNIT"
	}
	if runtime.GOOS == "windows" && os.Getenv("NSSM_SERVICE_NAME") != "" && unit() == "" {
		return "请配置 XH_WINDOWS_SERVICE"
	}
	if !regular(exe) {
		return "程序路径不可用"
	}
	return ""
}
func Status(dir string) []Job {
	dirs, _ := os.ReadDir(dir)
	jobs := []Job{}
	for i := len(dirs) - 1; i >= 0 && len(jobs) < 30; i-- {
		d := dirs[i]
		if !d.IsDir() || !strings.HasPrefix(d.Name(), "task-") {
			continue
		}
		var j Job
		if Read(filepath.Join(dir, d.Name(), "status.json"), &j) == nil && d.Name() == j.ID {
			jobs = append(jobs, j)
		}
	}
	return jobs
}

// Prune only updater-owned files in finished job directories. Run while
// holding the install lock, before creating a new job.
func Prune(dir string) {
	retained := 0
	for _, j := range Status(dir) {
		if !safeUnit.MatchString(j.ID) {
			continue
		}
		folder := filepath.Join(dir, j.ID)
		if j.State != "success" && j.State != "restored" && j.State != "failed" {
			continue
		}
		_ = os.Remove(filepath.Join(folder, "guard.exe"))
		if j.State == "failed" {
			continue
		} // keep recovery data for manual inspection
		_ = os.Remove(filepath.Join(folder, "rejected"))
		if j.State == "success" && regular(filepath.Join(folder, "previous")) {
			retained++
		}
		if retained > 2 || j.State == "restored" {
			_ = os.Remove(filepath.Join(folder, "previous"))
		}
	}
}

func Backup(dir, id string) ([]byte, string, error) {
	if !strings.HasPrefix(id, "task-") || !safeUnit.MatchString(id) {
		return nil, "", domain.ErrInvalidInput
	}
	folder := filepath.Join(dir, id)
	var p plan
	if Read(filepath.Join(folder, "plan.json"), &p) != nil || p.Job.ID != id || p.Epoch != release.Epoch {
		return nil, "", domain.ErrUpdateBlocked
	}
	b, e := binary(filepath.Join(folder, "previous"))
	if e != nil || hash(b) != p.OldSHA {
		return nil, "", domain.ErrUpdateSignature
	}
	return b, p.Job.From, nil
}
func Save(dir string, j Job) error { return Write(filepath.Join(dir, j.ID, "status.json"), j) }
func lock(dir string) *flock.Flock { return flock.New(filepath.Join(dir, "install.lock")) }
func Acquire(dir string) (*flock.Flock, error) {
	if e := Ensure(dir); e != nil {
		return nil, e
	}
	l := lock(dir)
	ok, e := l.TryLock()
	if e != nil || !ok {
		return nil, domain.ErrUpdating
	}
	return l, nil
}
func Busy(dir string) bool {
	if _, e := os.Stat(dir); e != nil {
		return false
	}
	l := lock(dir)
	ok, e := l.TryLock()
	if e != nil || !ok {
		return true
	}
	l.Unlock()
	return false
}
func Prepare(exe, addr string, j Job, data []byte) error {
	if Blocked(exe) != "" || !safeUnit.MatchString(j.ID) || !strings.HasPrefix(j.ID, "task-") {
		return domain.ErrUpdateBlocked
	}
	host, port, e := net.SplitHostPort(addr)
	if e != nil || (host != "" && host != "0.0.0.0" && host != "::" && host != "localhost" && host != "127.0.0.1") {
		return domain.ErrUpdateBlocked
	}
	if n, e := strconv.Atoi(port); e != nil || n < 1 || n > 65535 {
		return domain.ErrUpdateBlocked
	}
	folder := filepath.Join(Dir(exe), j.ID)
	old, e := binary(exe)
	if e != nil {
		return e
	}
	p := plan{Job: j, Name: filepath.Base(exe), PID: os.Getpid(), OldSHA: hash(old), NewSHA: hash(data), Unit: unit(), Epoch: release.Epoch, Address: "127.0.0.1:" + port}
	if err := Write(filepath.Join(folder, "plan.json"), p); err != nil {
		return err
	}
	guard := filepath.Join(folder, "guard.exe")
	f, e := os.OpenFile(guard, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0700)
	if e != nil {
		return e
	}
	if _, e = f.Write(old); e == nil {
		e = f.Sync()
	}
	if err := f.Close(); err != nil {
		return err
	}
	if e != nil {
		return e
	}
	cmd := exec.Command(guard, append([]string{Flag}, os.Args[1:]...)...)
	if p.Unit != "" && runtime.GOOS == "linux" {
		cmd = exec.Command("systemd-run", "--quiet", "--collect", "--uid="+strconv.Itoa(os.Geteuid()), "--unit=xh-watch-"+j.ID, "--working-directory="+filepath.Dir(exe), guard, Flag)
	}
	detach(cmd)
	if e = cmd.Start(); e != nil {
		return domain.ErrUpdateRestart
	}
	go cmd.Wait()
	if !wait(12*time.Second, func() bool { return regular(filepath.Join(folder, "ready")) }) {
		Write(filepath.Join(folder, "abort"), true)
		return domain.ErrUpdateRestart
	}
	if e = Apply(exe, filepath.Join(folder, "previous"), data, p.NewSHA); e != nil {
		Write(filepath.Join(folder, "abort"), true)
		return fmt.Errorf("%w: %v", domain.ErrUpdateBlocked, e)
	}
	return nil
}
func wait(d time.Duration, test func() bool) bool {
	end := time.Now().Add(d)
	for time.Now().Before(end) {
		if test() {
			return true
		}
		time.Sleep(350 * time.Millisecond)
	}
	return false
}
func healthy(p plan, version string) bool {
	c := http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r, e := c.Get("http://" + p.Address + HealthPath)
	if e != nil {
		return false
	}
	defer r.Body.Close()
	var v struct {
		Version string
		PID     int
		Ready   bool
	}
	return r.StatusCode == 200 && json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&v) == nil && v.Version == version && v.PID != p.PID && v.Ready
}
func service(name, action string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	if runtime.GOOS == "windows" {
		return exec.CommandContext(ctx, filepath.Join(os.Getenv("SystemRoot"), "System32", "sc.exe"), action, name).Run()
	}
	return exec.CommandContext(ctx, "systemctl", action, name).Run()
}
func start(p plan, target string) (*exec.Cmd, error) {
	if p.Unit != "" {
		if runtime.GOOS == "windows" {
			_ = service(p.Unit, "stop")
			if wait(30*time.Second, func() bool { return service(p.Unit, "start") == nil }) {
				return nil, nil
			}
			return nil, domain.ErrUpdateRestart
		}
		return nil, service(p.Unit, "restart")
	}
	// A direct restart must wait until the old HTTP listener is released.
	if !wait(25*time.Second, func() bool {
		c, err := net.DialTimeout("tcp", p.Address, 350*time.Millisecond)
		if err != nil {
			return true
		}
		c.Close()
		return false
	}) {
		return nil, domain.ErrUpdateRestart
	}
	cmd := exec.Command(target, os.Args[min(2, len(os.Args)):]...)
	return cmd, cmd.Start()
}
func watch(p plan, folder, target string, timeout time.Duration) error {
	j := p.Job
	save := func(state, msg string) { j.State = state; j.Error = msg; _ = Save(filepath.Dir(folder), j) }
	save("restarting", "")
	proc, e := start(p, target)
	if e == nil && wait(timeout, func() bool { return healthy(p, j.To) }) {
		save("success", "")
		return nil
	}
	save("restoring", "新版本未通过健康检查，正在恢复")
	if p.Unit != "" {
		_ = service(p.Unit, "stop")
	} else if proc != nil && proc.Process != nil {
		_ = proc.Process.Kill()
		_ = proc.Wait()
	}
	old, _, e := Backup(filepath.Dir(folder), j.ID)
	if e == nil {
		e = Apply(target, filepath.Join(folder, "rejected"), old, p.OldSHA)
	}
	if e == nil {
		_, e = start(p, target)
		if e == nil && wait(timeout, func() bool { return healthy(p, j.From) }) {
			save("restored", "新程序未通过健康检查，已恢复旧版")
			return nil
		}
	}
	save("failed", "自动恢复未完成，请检查备份及服务状态")
	return domain.ErrUpdateRestart
}

// RunWatch is entered before config loading, plugin startup or DB migration.
func RunWatch() error {
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	folder := filepath.Dir(exe)
	root := filepath.Dir(folder)
	var p plan
	if filepath.Base(root) != ".xh-updates" || filepath.Base(exe) != "guard.exe" || Read(filepath.Join(folder, "plan.json"), &p) != nil || p.Job.ID != filepath.Base(folder) || !safeUnit.MatchString(p.Name) || p.Unit != "" && !safeUnit.MatchString(p.Unit) || !regexp.MustCompile(`^127\.0\.0\.1:[0-9]{1,5}$`).MatchString(p.Address) {
		return domain.ErrUpdateBlocked
	}
	target := filepath.Join(filepath.Dir(root), p.Name)
	if err := Write(filepath.Join(folder, "ready"), true); err != nil {
		return err
	}
	l := lock(root)
	if !wait(90*time.Second, func() bool { ok, _ := l.TryLock(); return ok }) {
		return domain.ErrUpdating
	}
	defer l.Unlock()
	if regular(filepath.Join(folder, "abort")) {
		return nil
	}
	b, e := binary(target)
	if e != nil || hash(b) != p.NewSHA {
		p.Job.State = "failed"
		p.Job.Error = "替换中断或程序校验失败，请检查旧版备份"
		_ = Save(root, p.Job)
		return domain.ErrUpdateSignature
	}
	return watch(p, folder, target, 75*time.Second)
}
func Managed() bool { return unit() != "" }
func HasBackup(dir, id string) bool {
	if !safeUnit.MatchString(id) {
		return false
	}
	var p plan
	return Read(filepath.Join(dir, id, "plan.json"), &p) == nil && p.Epoch == release.Epoch && regular(filepath.Join(dir, id, "previous"))
}
