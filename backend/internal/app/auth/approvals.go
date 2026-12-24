package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"math/big"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
	"xiaoheiplay/internal/domain"
)

// AdminApprovals holds two-minute, single-use challenges for this server.
// A restart invalidates pending requests. Only the initiating browser gets
// the redemption secret. Neither scanning nor delivery grants a session.
type AdminApprovals struct {
	mu       sync.Mutex
	items    map[string]*challenge
	cooldown map[int64]time.Time
	changed  chan struct{}
}

const MaintenancePurpose = "maintenance"

type Approval struct {
	Purpose   string `json:"purpose,omitempty"`
	Message   string `json:"message,omitempty"`
	ID        string `json:"id"`
	Number    string `json:"number"`
	Method    string `json:"method"`
	IP        string `json:"ip"`
	Browser   string `json:"browser"`
	ExpiresAt int64  `json:"expires_at"`
}
type challenge struct {
	Approval
	session      [32]byte
	target       int64
	path, state  string
	stamp, proof [32]byte
	mfa          bool
}
type BrowserChallenge struct {
	Approval
	PollToken string `json:"poll_token"`
}

func adminStamp(u domain.User) [32]byte {
	return sha256.Sum256([]byte(u.PasswordHash + "\x00" + u.TOTPSecretEnc))
}

func (a *AdminApprovals) Start(now time.Time, method, path, ip, browser string, u domain.User) (BrowserChallenge, error) {
	return a.start(now, method, path, ip, browser, u, "", [32]byte{})
}

func (a *AdminApprovals) StartMaintenance(now time.Time, method, path, ip, browser string, u domain.User, session [32]byte) (BrowserChallenge, error) {
	if u.ID <= 0 || session == ([32]byte{}) || (method != "qr" && method != "push") {
		return BrowserChallenge{}, domain.ErrForbidden
	}
	return a.start(now, method, path, ip, browser, u, MaintenancePurpose, session)
}
func (a *AdminApprovals) start(now time.Time, method, path, ip, browser string, u domain.User, purpose string, session [32]byte) (BrowserChallenge, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.items == nil {
		a.items = make(map[string]*challenge)
		a.cooldown = make(map[int64]time.Time)
	}
	for id, until := range a.cooldown {
		if !until.After(now) {
			delete(a.cooldown, id)
		}
	}
	count := 0
	for id, x := range a.items {
		if x.ExpiresAt <= now.Unix() {
			delete(a.items, id)
			continue
		}
		if x.IP == ip {
			count++
		}
	}
	if len(a.items) >= 2048 || count >= 24 || method == "push" && a.cooldown[u.ID].After(now) {
		return BrowserChallenge{}, domain.ErrTooManyAttempts
	}
	if method == "push" {
		if u.ID <= 0 {
			return BrowserChallenge{}, domain.ErrForbidden
		}
		a.cooldown[u.ID] = now.Add(30 * time.Second)
		for _, x := range a.items {
			if x.target == u.ID && x.Method == "push" && x.state == "pending" {
				x.state = "cancelled"
			}
		}
	}
	var buf [48]byte
	rand.Read(buf[:])
	number, err := rand.Int(rand.Reader, big.NewInt(10000))
	if err != nil {
		return BrowserChallenge{}, fmt.Errorf("approval number: %w", err)
	}
	info := Approval{ID: hex.EncodeToString(buf[:16]), Number: fmt.Sprintf("%04d", number), Method: method, IP: ip, Browser: browser, ExpiresAt: now.Unix() + 120}
	if purpose == MaintenancePurpose {
		info.Purpose = purpose
		info.Message = "授权当前网页管理插件和系统更新。每次成功操作后，30 分钟内可继续操作。"
	}
	token := hex.EncodeToString(buf[16:])
	a.items[info.ID] = &challenge{Approval: info, session: session, target: u.ID, stamp: adminStamp(u), proof: sha256.Sum256([]byte(token)), path: path, state: "pending"}
	if method == "push" {
		a.notifyLocked()
	}
	return BrowserChallenge{info, token}, nil
}

func (a *AdminApprovals) notifyLocked() {
	if a.changed != nil {
		close(a.changed)
		a.changed = nil
	}
}

// Watch takes the snapshot and subscribes under the same lock, so a request
// cannot arrive in between. The signal carries no other account's data.
func (a *AdminApprovals) Watch(u domain.User) (Approval, <-chan struct{}) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.changed == nil {
		a.changed = make(chan struct{})
	}
	for _, x := range a.items {
		if x.Method == "push" && x.target == u.ID && x.state == "pending" && x.ExpiresAt > time.Now().Unix() && x.stamp == adminStamp(u) {
			return x.Approval, a.changed
		}
	}
	return Approval{}, a.changed
}

func (a *AdminApprovals) Pending(ctx context.Context, u domain.User, wait bool) Approval {
	for {
		info, wake := a.Watch(u)
		if info.ID != "" || !wait {
			return info
		}
		select {
		case <-ctx.Done():
			return Approval{}
		case <-wake:
		}
	}
}

func (x *challenge) check(now time.Time, u domain.User) error {
	if x == nil || x.ExpiresAt <= now.Unix() || x.state == "cancelled" {
		return domain.ErrApprovalExpired
	}
	if u.ID <= 0 || x.target != 0 && (x.target != u.ID || x.stamp != adminStamp(u)) {
		return domain.ErrForbidden
	}
	if x.state != "pending" && x.state != "scanned" {
		return domain.ErrApprovalResolved
	}
	return nil
}

// Scan binds an anonymous QR to the first authenticated administrator.
func (a *AdminApprovals) Scan(now time.Time, id string, u domain.User) (Approval, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	x := a.items[id]
	if err := x.check(now, u); err != nil {
		return Approval{}, err
	}
	if x.Method != "qr" {
		return Approval{}, domain.ErrForbidden
	}
	// The same administrator can recover the prompt if the scan response was lost.
	x.target = u.ID
	x.stamp = adminStamp(u)
	x.state = "scanned"
	return x.Approval, nil
}

func (a *AdminApprovals) Decide(now time.Time, id string, u domain.User, approve, mfa bool) error {
	return a.DecideFor(now, id, u, approve, mfa, "")
}
func (a *AdminApprovals) DecideFor(now time.Time, id string, u domain.User, approve, mfa bool, purpose string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	x := a.items[id]
	if err := x.check(now, u); err != nil {
		return err
	}
	if (approve && x.Purpose != purpose) || x.target != u.ID || !(x.state == "scanned" || x.Method == "push" && x.state == "pending") {
		return domain.ErrForbidden
	}
	if x.Method == "push" {
		a.notifyLocked()
	}
	x.state = "denied"
	if approve {
		x.state = "approved"
		x.mfa = mfa
	}
	log.Info().Int64("admin_id", u.ID).Str("method", x.Method).Str("decision", x.state).Str("purpose", purpose).Msg("admin app decision")
	return nil
}

type ApprovalResult struct {
	Status  string
	AdminID int64
	Path    string
	MFA     bool
	stamp   [32]byte
}

func (r ApprovalResult) ValidFor(u domain.User) bool {
	return r.Status == "approved" && r.AdminID == u.ID && u.Role == domain.UserRoleAdmin && u.Status == domain.UserStatusActive && adminStamp(u) == r.stamp
}

// Result atomically consumes terminal states, including denial and cancellation.
func (a *AdminApprovals) Result(now time.Time, id, secret string, cancel bool) (ApprovalResult, error) {
	return a.result(now, id, secret, cancel, "", [32]byte{})
}
func (a *AdminApprovals) MaintenanceResult(now time.Time, id, secret string, cancel bool, session [32]byte) (ApprovalResult, error) {
	return a.result(now, id, secret, cancel, MaintenancePurpose, session)
}
func (a *AdminApprovals) result(now time.Time, id, secret string, cancel bool, purpose string, session [32]byte) (ApprovalResult, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	x := a.items[id]
	proof := sha256.Sum256([]byte(secret))
	if x == nil || x.Purpose != purpose || x.session != session || subtle.ConstantTimeCompare(x.proof[:], proof[:]) != 1 {
		return ApprovalResult{}, domain.ErrForbidden
	}
	if x.ExpiresAt <= now.Unix() {
		x.state = "expired"
	} else if cancel {
		x.state = "cancelled"
	}
	if x.state != "pending" && x.state != "scanned" {
		delete(a.items, id)
		if x.Method == "push" {
			a.notifyLocked()
		}
	}
	return ApprovalResult{x.state, x.target, x.path, x.mfa, x.stamp}, nil
}
