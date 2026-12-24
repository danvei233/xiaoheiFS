package email

import (
	"bytes"
	"context"
	"io"
	"mime"
	"mime/quotedprintable"
	"net/mail"
	"strings"
	"testing"

	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/testutil"
)

func TestSender_Disabled(t *testing.T) {
	_, repo := testutil.NewTestDB(t, false)
	_ = repo.UpsertSetting(context.Background(), domain.Setting{Key: "smtp_enabled", ValueJSON: "false"})
	sender := NewSender(repo)
	if err := sender.Send(context.Background(), "a@example.com", "subj", "body"); err == nil {
		t.Fatalf("expected smtp disabled error")
	}
}

func TestIsHTMLContent(t *testing.T) {
	if !isHTMLContent("<html><body>hi</body></html>") {
		t.Fatalf("expected html content")
	}
	if isHTMLContent("plain text") {
		t.Fatalf("expected non-html")
	}
}

func TestChineseHTMLMessage(t *testing.T) {
	subject := "【云享互联】云服务器即将到期"
	body := "<div>" + strings.Repeat("中文验证码", 200) + "</div>"
	raw, err := buildMessage("a@example.org", "b@example.org", subject, body)
	if err != nil {
		t.Fatal(err)
	}
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	got, err := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject"))
	if err != nil || got != subject {
		t.Fatal("subject encoding", err)
	}
	decoded, err := io.ReadAll(quotedprintable.NewReader(msg.Body))
	if err != nil || string(decoded) != body || !strings.HasPrefix(msg.Header.Get("Content-Type"), "text/html") {
		t.Fatal("HTML encoding", err)
	}
}
