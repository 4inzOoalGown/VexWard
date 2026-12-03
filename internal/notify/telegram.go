package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/vulnix0x4/a-better-antivirus/internal/config"
)

// Telegram: a bot of your own (made with @BotFather in Telegram) writes to
// you. Its token is a password; the chat is yours with the bot, which ABA
// finds once you've written to it (TelegramChat).

const telegramAPI = "api.telegram.org"

// telegramBase is where the API is (a test points it at its own server).
var telegramBase = "https://" + telegramAPI

func (s *Sender) telegram(ctx context.Context, m Message) error {
	tg := s.Phone.Telegram
	if tg.ChatID == "" {
		return errors.New("no Telegram chat yet: write to your bot, then save the settings again")
	}
	// Plain text (no Markdown or HTML: a program's name can't format, or
	// link, anything); quiet below warnings.
	b, _ := json.Marshal(map[string]any{"chat_id": tg.ChatID, "text": m.Title + "\n\n" + m.Body,
		"disable_notification": m.Priority < 4, "disable_web_page_preview": true})
	req, err := http.NewRequestWithContext(ctx, "POST", telegramBase+"/bot"+tg.BotToken+"/sendMessage", bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	return s.do(req)
}

// TelegramChat finds the chat a bot's owner opened with it: the newest
// private chat that wrote to the bot (getUpdates keeps a day of them). The
// error says what to do when there's none.
func TelegramChat(ctx context.Context, token string, cache *DialCache) (string, error) {
	if !config.ValidTelegramToken(token) {
		return "", errors.New("that isn't a Telegram bot's token (@BotFather gives it: 123456789:AA…)")
	}
	s := NewSender(config.PhoneConfig{Kind: "telegram", Telegram: config.TelegramConfig{BotToken: token}}, cache)
	id, err := s.telegramChat(ctx)
	if err != nil {
		return "", s.hidden(err)
	}
	return id, nil
}

func (s *Sender) telegramChat(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", telegramBase+"/bot"+s.Phone.Telegram.BotToken+"/getUpdates?limit=100", nil)
	if err != nil {
		return "", err
	}
	resp, err := s.client().Do(req)
	if err != nil {
		return "", s.hidden(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusNotFound {
		return "", errors.New("Telegram doesn't know this bot's token: copy it again from @BotFather")
	}
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("%s: HTTP %d", telegramAPI, resp.StatusCode)
	}
	return newestChat(body)
}

// newestChat is the newest private chat in a getUpdates answer.
func newestChat(body []byte) (string, error) {
	var out struct {
		OK     bool `json:"ok"`
		Result []struct {
			Message *struct {
				Chat struct {
					ID   int64  `json:"id"`
					Type string `json:"type"`
				} `json:"chat"`
			} `json:"message"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &out); err != nil || !out.OK {
		return "", errors.New("Telegram's answer made no sense")
	}
	for i := len(out.Result) - 1; i >= 0; i-- {
		if m := out.Result[i].Message; m != nil && m.Chat.Type == "private" {
			return strconv.FormatInt(m.Chat.ID, 10), nil
		}
	}
	return "", errors.New("your bot has no message from you yet: open it in Telegram, press Start (or write anything), then save again")
}

// Senders send each message to every way alerts go (Secrets.Phones): yours,
// and the second if there is one. One that got a message isn't sent it
// again when Send is tried again, so a retry reaches only the ones that
// missed it.
type Senders struct {
	list []*Sender
	sent []bool
}

// NewSenders is Senders for the phone alerts set up in sec.
func NewSenders(sec *config.Secrets, cache *DialCache) *Senders {
	m := &Senders{}
	for _, p := range sec.Phones() {
		m.list = append(m.list, NewSender(p, cache))
	}
	m.sent = make([]bool, len(m.list))
	return m
}

// Send sends msg to each that hasn't had it; the error says what failed
// (with "second: " before the second's).
func (m *Senders) Send(ctx context.Context, msg Message) error {
	var errs []error
	for i, s := range m.list {
		if m.sent[i] {
			continue
		}
		if err := s.Send(ctx, msg); err != nil {
			if i > 0 {
				err = fmt.Errorf("second: %w", err)
			}
			errs = append(errs, err)
			continue
		}
		m.sent[i] = true
	}
	return errors.Join(errs...)
}

// Hosts are the hosts of all of them.
func (m *Senders) Hosts() []string {
	var out []string
	for _, s := range m.list {
		out = append(out, s.Hosts()...)
	}
	return out
}
