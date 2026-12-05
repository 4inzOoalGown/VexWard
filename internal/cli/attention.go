package cli

import (
	"fmt"
	"runtime"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/vulnix0x4/a-better-antivirus/internal/config"
	"github.com/vulnix0x4/a-better-antivirus/internal/install"
	"github.com/vulnix0x4/a-better-antivirus/internal/paths"
	"github.com/vulnix0x4/a-better-antivirus/internal/platform"
	"github.com/vulnix0x4/a-better-antivirus/internal/ui"
)

// How a catch gets your attention on this computer: the notification's
// sound, (Windows) the screen flashing a few times, and the popup waiting
// for a game in full screen (game mode).

// flashSupported: only Windows draws the flash for now.
var flashSupported = runtime.GOOS == "windows"

func attentionCmds() []*cobra.Command {
	sound := choiceSetting("alert-sound", "The sound of the notification at a catch",
		"What the notification sounds like when VexWard catches something: the system's alarm (alarm, the\n"+
			"default), its usual notification sound (chime), or nothing (off). Phone alerts aren't changed.",
		config.Sounds, true,
		func(c *config.Config) string { return c.Sound() },
		func(c *config.Config, v string) {
			c.AlertSound = v
			if v == config.SoundAlarm {
				c.AlertSound = ""
			}
		},
		map[string]string{
			config.SoundAlarm: "A catch sounds the alarm.",
			config.SoundChime: "A catch makes the usual notification sound.",
			config.SoundOff:   "A catch makes no sound.",
		})
	flash := choiceSetting("alert-flash", "Flash the screen at a catch",
		"Flashes the whole screen red three times, slowly, when VexWard catches something, so you notice it\n"+
			"over a game or a film. Off unless switched on. (Windows.)",
		[]string{"on", "off"}, flashSupported,
		func(c *config.Config) string {
			if c.AlertFlash {
				return "on"
			}
			return "off"
		},
		func(c *config.Config, v string) { c.AlertFlash = v == "on" },
		map[string]string{"on": "The screen flashes at a catch.", "off": "The screen doesn't flash at a catch."})
	game := choiceSetting("game-mode", "Game mode",
		"While a game or a film fills the screen, the popup at a catch waits until it's closed or you\n"+
			"switch away, instead of throwing you out of it. The program is frozen meanwhile; the sound, the\n"+
			"flash and the phone alert come at once. On unless switched off. (Windows.)",
		[]string{"on", "off"}, flashSupported,
		func(c *config.Config) string {
			if c.GameModeOff {
				return "off"
			}
			return "on"
		},
		func(c *config.Config, v string) { c.GameModeOff = v == "off" },
		map[string]string{"on": "The popup waits until the game or film in full screen is closed.",
			"off": "The popup opens at once, over a game in full screen too."})
	return []*cobra.Command{sound, flash, game}
}

// choiceSetting is `vexward <name> [choice]` for a setting in the config that
// the service follows (install.Reload): without a choice, it says which.
func choiceSetting(name, short, long string, choices []string, supported bool, get func(*config.Config) string, set func(*config.Config, string), words map[string]string) *cobra.Command {
	return &cobra.Command{
		Use:   name + " [" + strings.Join(choices, "|") + "]",
		Short: short,
		Long:  long,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !supported {
				return platform.Unsupported(strings.ToLower(short[:1]) + short[1:])
			}
			if err := requireAdmin(); err != nil {
				return err
			}
			cfg, err := mustConfig()
			if err != nil {
				return err
			}
			if len(args) == 0 {
				v := get(cfg)
				setDetails(map[string]any{"value": v})
				fmt.Println(short + ": " + ui.Good.Render(v) + ".  " + ui.Hint("Change:", paths.AliasName+" "+name+" "+strings.Join(choices, "|")))
				return nil
			}
			v := strings.ToLower(args[0])
			if !slices.Contains(choices, v) {
				return exitf("use `aba %s %s`", name, strings.Join(choices, "` or `aba "+name+" "))
			}
			if get(cfg) != v {
				set(cfg, v)
				if err := config.SaveConfig(cfg); err != nil {
					return err
				}
			}
			setDetails(map[string]any{"value": v})
			fmt.Println(ui.Good.Render(ui.IconOK) + " " + words[v])
			return install.Reload()
		},
	}
}
