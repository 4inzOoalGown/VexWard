package notify

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/vulnix0x4/a-better-antivirus/internal/config"
)

const testBot = "123456789:AAEhBP0av28aaaaaaaaaaaaaaaaaaaaaaaa"

func TestTelegramSendAndChat(t *testing.T) {
	var paths []string
	var sent map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if strings.HasSuffix(r.URL.Path, "/getUpdates") {
			io.WriteString(w, `{"ok":true,"result":[{"message":{"chat":{"id":11,"type":"private"}}},{"message":{"chat":{"id":-5,"type":"group"}}},{"edited_message":{}}]}`)
			return
		}
		b, _ := io.ReadAll(r.Body)
		json.Unmarshal(b, &sent)
	}))
	defer srv.Close()
	old := telegramBase
	telegramBase = srv.URL
	defer func() { telegramBase = old }()

	chat, err := TelegramChat(context.Background(), testBot, nil)
	if err != nil || chat != "11" {
		t.Fatalf("chat = %q, %v; want the private one", chat, err)
	}
	s := NewSender(config.PhoneConfig{Kind: "telegram", Telegram: config.TelegramConfig{BotToken: testBot, ChatID: chat}}, nil)
	if err := s.Send(context.Background(), Message{Title: "Köder gelesen", Body: "evil.exe", Priority: 3}); err != nil {
		t.Fatal(err)
	}
	if paths[1] != "/bot"+testBot+"/sendMessage" || sent["chat_id"] != "11" || sent["text"] != "Köder gelesen\n\nevil.exe" || sent["disable_notification"] != true {
		t.Fatalf("sent %v to %v", sent, paths)
	}
	if _, err := TelegramChat(context.Background(), "nope", nil); err == nil {
		t.Fatal("a bad token was taken")
	}
}

func TestNewestChatNone(t *testing.T) {
	if _, err := newestChat([]byte(`{"ok":true,"result":[]}`)); err == nil || !strings.Contains(err.Error(), "no message") {
		t.Fatalf("err = %v", err)
	}
	if _, err := newestChat([]byte(`{"ok":false}`)); err == nil {
		t.Fatal("not ok was taken")
	}
}

// A retry reaches only the one that missed the message; the second's error
// says it's the second.
func TestSendersRetryOnlyTheMissed(t *testing.T) {
	var good, bad int
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { good++ }))
	defer ok.Close()
	fail := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bad++
		if bad == 1 {
			w.WriteHeader(500)
		}
	}))
	defer fail.Close()
	sec := &config.Secrets{
		Phone:      config.PhoneConfig{Kind: "discord", Discord: config.DiscordConfig{WebhookURL: ok.URL + "/api/webhooks/1/a"}},
		PhoneExtra: config.PhoneConfig{Kind: "discord", Discord: config.DiscordConfig{WebhookURL: fail.URL + "/api/webhooks/2/b"}},
	}
	m := NewSenders(sec, nil)
	err := m.Send(context.Background(), Message{Title: "t", Body: "b"})
	if err == nil || !strings.HasPrefix(err.Error(), "second: ") {
		t.Fatalf("err = %v", err)
	}
	if err := m.Send(context.Background(), Message{Title: "t", Body: "b"}); err != nil {
		t.Fatal(err)
	}
	if good != 1 || bad != 2 {
		t.Fatalf("first got %d, second %d", good, bad)
	}
}

// A program's name can't break a phone alert: no control characters in the
// title, nothing over what the channel takes.
func TestFitMakesEveryChannelTakeIt(t *testing.T) {
	m := fit(Message{Title: "steal\x7f\nContent-Type: x" + strings.Repeat("é", 400), Body: strings.Repeat("a\x1b\n", 3000)}, "discord")
	if strings.ContainsAny(m.Title, "\x7f\n\x1b") || strings.Contains(m.Body, "\x1b") {
		t.Fatalf("control characters left: %q", m.Title)
	}
	if utf8.RuneCountInString(m.Title) > 250 || utf8.RuneCountInString(m.Body) > 3800 {
		t.Fatalf("too long: %d %d", utf8.RuneCountInString(m.Title), utf8.RuneCountInString(m.Body))
	}
	if p := fit(Message{Body: strings.Repeat("x", 2000)}, "pushover"); utf8.RuneCountInString(p.Body) > 1000 {
		t.Fatal("pushover body not cut")
	}
}

func TestNtfyTitleKeepsItsLetters(t *testing.T) {
	var title string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { title = r.URL.Query().Get("title") }))
	defer srv.Close()
	s := NewSender(config.PhoneConfig{Kind: "ntfy", Ntfy: config.NtfyConfig{Server: srv.URL, Topic: "t"}}, nil)
	if err := s.Send(context.Background(), Message{Title: "Wochenübersicht", Body: "x"}); err != nil {
		t.Fatal(err)
	}
	if title != "Wochenübersicht" {
		t.Fatalf("title = %q", title)
	}
}
