package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/vulnix0x4/a-better-antivirus/internal/config"
	"github.com/vulnix0x4/a-better-antivirus/internal/fullscan"
	"github.com/vulnix0x4/a-better-antivirus/internal/install"
	"github.com/vulnix0x4/a-better-antivirus/internal/ui"
)

// `vexward full-scan` and `vexward self-test`: the monthly full scan of the
// computer (package fullscan) and the weekly self-test, both on unless
// switched off, both in the weekly summary.

func checksCmds() []*cobra.Command {
	scan := &cobra.Command{
		Use:   "full-scan [on|off|now]",
		Short: "The monthly full scan of the computer",
		Long: "Once a month VexWard asks the system's own scanner to look at everything: Microsoft Defender's\n" +
			"full scan on Windows, ClamAV on Linux where it's installed (macOS has none a program can start).\n" +
			"What it found goes to your phone and into the weekly summary. On unless switched off.\n" +
			"`vexward full-scan now` runs one now and waits for it (it can take an hour or more).",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireAdmin(); err != nil {
				return err
			}
			cfg, err := mustConfig()
			if err != nil {
				return err
			}
			name := fullscan.Scanner()
			if len(args) == 0 {
				return fullScanStatus(cfg, name)
			}
			switch v := strings.ToLower(args[0]); v {
			case "on", "off":
				if cfg.FullScanOff != (v == "off") {
					cfg.FullScanOff = v == "off"
					if err := config.SaveConfig(cfg); err != nil {
						return err
					}
				}
				setDetails(map[string]any{"value": v, "scanner": name})
				if v == "off" {
					fmt.Println(ui.Good.Render(ui.IconOK) + " No monthly full scan.")
				} else if name == "" {
					fmt.Println(ui.Good.Render(ui.IconOK) + " The monthly full scan is on, but " + ui.Bad.Render("there's no scanner here to do it with") + ui.Dim.Render(" (Linux: install ClamAV)."))
				} else {
					fmt.Println(ui.Good.Render(ui.IconOK) + " " + name + " scans the whole computer once a month.")
				}
				return install.Reload()
			case "now":
				if name == "" {
					return exitf("%v (Linux: install ClamAV)", fullscan.ErrNoScanner)
				}
				ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
				defer stop()
				fmt.Println(ui.Dim.Render("A full scan with " + name + ": this can take an hour or more. Ctrl+C stops it."))
				step("A full scan with " + name + " started.")
				now := time.Now()
				config.UpdateState(func(st *config.State) error {
					st.FullScan = config.FullScanState{Tried: now, Started: now, Outcome: fullscan.OutcomeRunning, Scanner: name}
					return nil
				})
				res := fullscan.Run(ctx, cfg.User.Profile)
				if err := config.UpdateState(func(st *config.State) error { st.FullScan = res; return nil }); err != nil {
					return err
				}
				return fullScanStatus(cfg, name)
			}
			return exitf("use `vexward full-scan on`, `vexward full-scan off` or `vexward full-scan now`")
		},
	}
	self := &cobra.Command{
		Use:   "self-test [on|off]",
		Short: "The weekly self-test",
		Long: "Once a week VexWard runs its safe test by itself, quietly: a harmless fake stealer reads a bait, and\n" +
			"the weekly summary says whether VexWard caught it (your phone hears at once if it didn't). No popup,\n" +
			"no phone alert for the test itself. On unless switched off. `vexward test` runs it with you watching.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireAdmin(); err != nil {
				return err
			}
			cfg, err := mustConfig()
			if err != nil {
				return err
			}
			if len(args) == 0 {
				st, _ := config.LoadState()
				on := "on"
				if cfg.SelfTestOff {
					on = "off"
				}
				var t config.SelfTestState
				if st != nil {
					t = st.SelfTest
				}
				setDetails(map[string]any{"value": on, "last": t})
				fmt.Println("Weekly self-test: " + ui.Good.Render(on) + ".  " + ui.Hint("Change:", "vexward self-test on|off"))
				switch {
				case t.Time.IsZero():
					fmt.Println(ui.Dim.Render("None yet."))
				case t.OK:
					fmt.Printf("Last: %s, caught in %d ms.\n", t.Time.Local().Format("2 Jan 2006 15:04"), t.LatencyMS)
				default:
					fmt.Printf("Last: %s, %s.\n", t.Time.Local().Format("2 Jan 2006 15:04"), ui.Bad.Render(t.Detail))
				}
				return nil
			}
			v := strings.ToLower(args[0])
			if v != "on" && v != "off" {
				return exitf("use `vexward self-test on` or `vexward self-test off`")
			}
			if cfg.SelfTestOff != (v == "off") {
				cfg.SelfTestOff = v == "off"
				if err := config.SaveConfig(cfg); err != nil {
					return err
				}
			}
			setDetails(map[string]any{"value": v})
			if v == "on" {
				fmt.Println(ui.Good.Render(ui.IconOK) + " VexWard tests itself once a week, quietly.")
			} else {
				fmt.Println(ui.Good.Render(ui.IconOK) + " No weekly self-test.")
			}
			return install.Reload()
		},
	}
	return []*cobra.Command{scan, self}
}

// fullScanStatus says whether the monthly scan is on, with what, and how
// the last one went.
func fullScanStatus(cfg *config.Config, name string) error {
	st, _ := config.LoadState()
	var fs config.FullScanState
	if st != nil {
		fs = st.FullScan
	}
	on := "on"
	if cfg.FullScanOff {
		on = "off"
	}
	setDetails(map[string]any{"value": on, "scanner": name, "last": fs})
	with := name
	if with == "" {
		with = "no scanner here"
	}
	fmt.Println("Monthly full scan: " + ui.Good.Render(on) + " (" + with + ").  " + ui.Hint("Change:", "vexward full-scan on|off|now"))
	if fs.Started.IsZero() {
		fmt.Println(ui.Dim.Render("None yet."))
		return nil
	}
	when := fs.Started.Local().Format("2 Jan 2006 15:04")
	switch fs.Outcome {
	case fullscan.OutcomeRunning:
		fmt.Println("Running since " + when + ".")
	case fullscan.OutcomeClean:
		fmt.Println("Last: " + when + ", " + ui.Good.Render("nothing found") + ".")
	case fullscan.OutcomeFound:
		fmt.Printf("Last: %s, %s:\n", when, ui.Bad.Render(fmt.Sprintf("%d found", fs.Found)))
		for _, it := range fs.Items {
			fmt.Println("  • " + it)
		}
		if fs.Scanner == "Microsoft Defender" {
			fmt.Println(ui.Dim.Render("Microsoft Defender dealt with it as it's set up to: Windows Security › Protection history."))
		} else {
			fmt.Println(ui.Dim.Render("ClamAV only reports: the files are where they were."))
		}
	default:
		fmt.Println("Last: " + when + ", " + ui.Bad.Render("didn't finish") + ": " + fs.Detail)
	}
	return nil
}
