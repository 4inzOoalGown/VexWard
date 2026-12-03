package config

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"strings"

	"github.com/vulnix0x4/a-better-antivirus/internal/paths"
)

// Secrets hold credentials for phone alerts and canary tokens. The file is
// encrypted with a key the operating system keeps for this machine (DPAPI on
// Windows) and only the system and administrators may open it, so malware
// running as the user can't read your webhook or SMTP password. Both halves
// are in protect_<os>.go.
type Secrets struct {
	Phone  PhoneConfig  `json:"phone"`
	Canary CanaryConfig `json:"canary"`
	// PhoneExtra is a second way alerts go, to someone else (a parent, a
	// partner) or the same person another way: it gets what Phone gets.
	PhoneExtra PhoneConfig `json:"phoneExtra,omitzero"`

	// ClipboardSeed (hex) is what the clipboard bait's addresses and their
	// keys are made from (see clipbait.Keys).
	ClipboardSeed string `json:"clipboardSeed,omitempty"`
}

type PhoneConfig struct {
	Kind     string         `json:"kind"` // "" | ntfy | pushover | discord | telegram | email
	Ntfy     NtfyConfig     `json:"ntfy,omitempty"`
	Pushover PushoverConfig `json:"pushover,omitempty"`
	Discord  DiscordConfig  `json:"discord,omitempty"`
	Telegram TelegramConfig `json:"telegram,omitempty"`
	Email    EmailConfig    `json:"email,omitempty"`
}

// TelegramConfig is a Telegram bot of your own (made with @BotFather) and
// the chat it writes to: yours with it (found once you've written to it).
type TelegramConfig struct {
	BotToken string `json:"botToken"`
	ChatID   string `json:"chatId"`
}

type NtfyConfig struct {
	Server string `json:"server"` // default https://ntfy.sh
	Topic  string `json:"topic"`
	Token  string `json:"token,omitempty"`
}

type PushoverConfig struct {
	AppToken string `json:"appToken"`
	UserKey  string `json:"userKey"`
}

type DiscordConfig struct {
	WebhookURL string `json:"webhookUrl"`
}

type EmailConfig struct {
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	From        string `json:"from"`
	To          string `json:"to"`
	ImplicitTLS bool   `json:"implicitTls"` // port 465 style
}

type CanaryConfig struct {
	Email  string        `json:"email,omitempty"`
	Tokens []CanaryToken `json:"tokens,omitempty"`
}

type CanaryToken struct {
	Kind      string `json:"kind"` // aws_keys | web
	Token     string `json:"token"`
	AuthToken string `json:"authToken"`
	ManageURL string `json:"manageUrl"`
	BaitID    string `json:"baitId"`
	// Kind-specific payload (access key id/secret/region, or URL).
	Data map[string]string `json:"data"`
}

func (p PhoneConfig) Enabled() bool { return p.Kind != "" }

// Phones are the ways alerts go that are set up: Phone, then PhoneExtra.
func (s *Secrets) Phones() []PhoneConfig {
	var out []PhoneConfig
	if s == nil {
		return nil
	}
	for _, p := range []PhoneConfig{s.Phone, s.PhoneExtra} {
		if p.Enabled() {
			out = append(out, p)
		}
	}
	return out
}

// AnyPhone reports whether alerts go to a phone at all.
func (s *Secrets) AnyPhone() bool { return len(s.Phones()) > 0 }

func (p PhoneConfig) Describe() string {
	switch p.Kind {
	case "ntfy":
		srv := p.Ntfy.Server
		if srv == "" {
			srv = "https://ntfy.sh"
		}
		return "ntfy (" + strings.TrimSuffix(srv, "/") + "/" + mask(p.Ntfy.Topic) + ")"
	case "pushover":
		return "Pushover"
	case "discord":
		return "Discord webhook"
	case "telegram":
		return "Telegram"
	case "email":
		return "Email to " + p.Email.To
	}
	return "off"
}

// Mask shows a secret's first and last two characters only.
func Mask(s string) string { return mask(s) }

// mask shows a secret's last two characters at most (enough to tell two
// apart), never its length or how it starts.
func mask(s string) string {
	if len(s) < 10 {
		return "********"
	}
	return "********" + s[len(s)-2:]
}

func LoadSecrets() (*Secrets, error) {
	b, err := os.ReadFile(paths.SecretsFile())
	if errors.Is(err, os.ErrNotExist) {
		return &Secrets{}, nil
	}
	if err != nil {
		return nil, err
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(b)))
	if err != nil {
		return nil, err
	}
	plain, err := unprotect(raw)
	if err != nil {
		return nil, err
	}
	s := &Secrets{}
	return s, json.Unmarshal(plain, s)
}

// UpdateSecrets loads the secrets, has fn change them and saves them, all
// under a lock the service and the CLI share, so neither writes over what
// the other changed in between (the clipboard seed, a phone set up).
// Secrets that couldn't be read are never saved over. Nothing slow (the
// network) in fn: everyone else waits.
func UpdateSecrets(fn func(*Secrets) error) error {
	unlock, err := lockSecrets()
	if err != nil {
		return err
	}
	defer unlock()
	s, err := LoadSecrets()
	if err != nil {
		return err
	}
	if err := fn(s); err != nil {
		return err
	}
	return SaveSecrets(s)
}

func SaveSecrets(s *Secrets) error {
	plain, err := json.Marshal(s)
	if err != nil {
		return err
	}
	enc, err := protect(plain)
	if err != nil {
		return err
	}
	if err := writeFileAtomic(paths.SecretsFile(), []byte(base64.StdEncoding.EncodeToString(enc))); err != nil {
		return err
	}
	// The system and administrators only, whatever the folder it's in allows.
	return restrictSecrets(paths.SecretsFile())
}
