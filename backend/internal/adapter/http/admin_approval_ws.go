package http

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// AdminApprovalWS is a read-only foreground subscription. Scans and decisions
// use the same authenticated REST endpoints as the long-polling client.
func (h *Handler) AdminApprovalWS(c *gin.Context) {
	session, status, code := h.approvalSession(c, true)
	if status != 0 {
		approvalError(c, status, code)
		return
	}
	upgrader := websocket.Upgrader{HandshakeTimeout: 5 * time.Second}
	ws, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer ws.Close()
	done := make(chan struct{})
	ws.SetReadLimit(1024)
	renew := func(string) error { return ws.SetReadDeadline(time.Now().Add(60 * time.Second)) }
	_ = renew("")
	ws.SetPongHandler(renew)
	go func() {
		defer close(done)
		// NextReader processes control frames. Application messages are not accepted.
		if _, _, err := ws.NextReader(); err == nil {
			_ = ws.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(1008, "read_only"), time.Now().Add(time.Second))
		}
	}()
	heartbeat := time.NewTicker(20 * time.Second)
	defer heartbeat.Stop()
	expiry := time.NewTimer(time.Until(time.Unix(session.expires, 0)))
	defer expiry.Stop()
	deadline := time.NewTimer(time.Hour)
	deadline.Stop()
	defer deadline.Stop()
	closeAuth := func(status int, code string) {
		_ = ws.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(4000+status, code), time.Now().Add(time.Second))
	}
	first := true
	last := ""
	recheck := false
	for {
		pending, changed := h.approvals.Watch(session.user)
		if recheck || !first && pending.ID != last {
			if _, status, code = h.approvalSession(c, true); status != 0 {
				closeAuth(status, code)
				return
			}
			recheck = false
		}
		if first || pending.ID != last {
			first = false
			last = pending.ID
			deadline.Stop()
			var payload any
			if pending.ID != "" {
				payload = pending
				deadline.Reset(time.Until(time.Unix(pending.ExpiresAt, 0)))
			}
			_ = ws.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if ws.WriteJSON(gin.H{"type": "approval.sync", "server_time": time.Now().Unix(), "pending": payload}) != nil {
				return
			}
		}
		select {
		case <-done:
			return
		case <-c.Request.Context().Done():
			return
		case <-expiry.C:
			closeAuth(401, "invalid_token")
			return
		case <-heartbeat.C:
			if ws.WriteControl(websocket.PingMessage, nil, time.Now().Add(5*time.Second)) != nil {
				return
			}
			recheck = true
		case <-deadline.C:
		case <-changed:
		}
	}
}
