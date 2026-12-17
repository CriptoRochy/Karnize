// Karnize freezes chosen apps the moment your network or public IP changes,
// and closes them if an allowed IP doesn't come back.
//
//	karnize                 start in the menu bar / tray
//	karnize status          what's going on right now
//	karnize allow [IP|CC]   allow the current IP, a given IP/subnet or a country
//	karnize config          print the config path
//	karnize autostart on|off
//	karnize headless        run without a tray icon (servers, Linux without a tray)
//	karnize version
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gofrs/flock"

	"github.com/CriptoRochy/Karnize/internal/app"
	"github.com/CriptoRochy/Karnize/internal/config"
	"github.com/CriptoRochy/Karnize/internal/deviceroute"
	"github.com/CriptoRochy/Karnize/internal/guard"
	"github.com/CriptoRochy/Karnize/internal/netwatch"
	"github.com/CriptoRochy/Karnize/internal/procs"
	"github.com/CriptoRochy/Karnize/internal/ui"
	"github.com/CriptoRochy/Karnize/internal/update"
	"github.com/CriptoRochy/Karnize/internal/window"
)

var version = "dev"

func main() {
	attachConsole()
	if len(os.Args) > 1 {
		if err := cli(os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, "karnize:", err)
			os.Exit(1)
		}
		return
	}
	run(true, false)
}

func setupLang(cfg *config.Config) {
	ui.Lang = app.Language(cfg.Language)
	config.CommentLang = ui.Lang
}

func run(tray, showPanel bool) {
	if err := os.MkdirAll(app.Dir(), 0o755); err != nil {
		fatal(err)
	}
	ui.Lang = app.Language("auto")
	if supervise() {
		return
	}
	// One instance only. A second one (double-click, autostart) just says where the first is.
	lock := flock.New(app.LockPath())
	// After an update the old version may still be exiting: wait a little for the lock.
	ok := false
	for i := 0; i < 10 && !ok; i++ {
		if ok, _ = lock.TryLock(); !ok {
			time.Sleep(500 * time.Millisecond)
		}
	}
	if !ok {
		if showPanel {
			ui.OpenPanel()
			return
		}
		if data, err := os.ReadFile(app.ConfigPath()); err == nil {
			if c, err := config.Parse(data); err == nil {
				setupLang(c)
			}
		}
		app.Notify(ui.T("already.t"), ui.T("already.b"))
		return // exit 0: launchd must not restart us for this
	}
	defer lock.Unlock()

	// The comment language of a fresh config.yaml follows the system.
	ui.Lang = app.Language("auto")
	config.CommentLang = ui.Lang
	cfg, created, err := config.Load(app.ConfigPath())
	if err != nil {
		app.Logf("config.yaml: %v - default settings are used", err)
		app.Notify(ui.T("cfg.error.t"), ui.T("cfg.error.b", err))
		cfg = config.Default()
	}
	setupLang(cfg)
	if created && os.Getenv("KARNIZE_DIR") == "" {
		// First start: run at login by default, it's a kill switch after all.
		_ = app.SetAutostart(true)
	}
	app.Logf("Karnize %s started", version)
	update.Cleanup()

	ctx, cancel := context.WithCancel(context.Background())
	r := app.NewRunner(ctx, cfg, created)
	r.OnConfigError = func(err error) { app.Notify(ui.T("cfg.error.t"), ui.T("cfg.error.b", err)) }
	stats := app.LoadStats()
	srv := &ui.Server{G: r.G, CheckHapp: r.CheckHapp, Stats: stats, Version: version}
	panelErr := srv.Start(ctx)
	if panelErr != nil {
		app.Logf("panel server: %v", panelErr)
	}

	done := make(chan struct{})
	go func() { r.Run(); close(done) }()
	if cfg.HappConnectOnStart {
		connectHappOnStart()
	}
	stop := func() {
		cancel()
		<-done // Run un-freezes everything before returning
		app.Logf("Karnize stopped")
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)

	if !tray {
		r.G.OnChange(func(snap guard.Snapshot, evs []guard.Event) {
			stats.Record(snap.Counters, time.Now())
			ui.HeadlessRender(snap, evs)
		})
		<-sig
		stop()
		return
	}
	t := &ui.Tray{G: r.G, Version: version, OnQuit: stop, Stats: stats}
	srv.UpdateAvailable, srv.InstallUpdate = t.UpdateAvailable, t.InstallUpdate
	if showPanel && panelErr == nil {
		ui.OpenPanel()
	}
	go func() {
		<-sig
		stop()
		os.Exit(0)
	}()
	t.Run()
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "karnize:", err)
	os.Exit(1)
}

func cli(args []string) error {
	if args[0] == "router" {
		return deviceroute.Run(args[1:])
	}
	// Read, never create: the first start of the app itself must see a missing
	// config, that's how it knows to turn on autostart and allow the current IP.
	cfg := config.Default()
	if data, err := os.ReadFile(app.ConfigPath()); err == nil {
		if cfg, err = config.Parse(data); err != nil {
			return fmt.Errorf("%s: %w", app.ConfigPath(), err)
		}
	}
	setupLang(cfg)
	switch args[0] {
	case "status":
		return status(cfg)
	case "allow":
		return allow(cfg, args[1:])
	case "config":
		fmt.Println(app.ConfigPath())
		return nil
	case "autostart":
		if len(args) < 2 || (args[1] != "on" && args[1] != "off") {
			return errors.New("usage: karnize autostart on|off")
		}
		return app.SetAutostart(args[1] == "on")
	case "--open-panel":
		run(true, true)
		return nil
	case "headless":
		run(false, false)
		return nil
	case "update":
		return selfUpdate()
	case "panel":
		return openPanel()
	case "version", "--version", "-v":
		fmt.Println("karnize", version)
		return nil
	case "help", "--help", "-h":
		fmt.Print(usage)
		return nil
	}
	return fmt.Errorf("unknown command %q\n\n%s", args[0], usage)
}

const usage = `Karnize - kill switch for apps: freezes them when your network or IP changes.

  karnize                 start in the menu bar / tray
  karnize status          current IP, country and state
  karnize allow           allow the current IP
  karnize allow 1.2.3.4   allow an IP or a subnet (1.2.3.0/24)
  karnize allow NL        allow a country
  karnize config          print the config file path
  karnize autostart on|off
  karnize --open-panel    start Karnize and open its panel
  karnize panel           open the Karnize panel
  karnize update          install the latest version
  karnize headless        run without a tray icon
  karnize version
  karnize router status    show the Windows system router status

https://github.com/CriptoRochy/Karnize
`

// status checks with the user's own settings (ip_services, min_agree), not the defaults,
// so it agrees with what the running app decides.
func status(cfg *config.Config) error {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	geo := netwatch.NewGeo()
	r, err := netwatch.PublicIP(ctx, cfg.IPServices, 4*time.Second, false)
	if err != nil {
		fmt.Println("IP:      -", "(offline)")
	} else {
		fmt.Println("IP:     ", ui.IPWithCountry(r.IP, geo.Country(ctx, r.IP, 4*time.Second)))
		if len(r.Others) > 0 {
			fmt.Println("         other services say:", strings.Join(r.Others, ", "))
		}
	}
	if cfg.CheckIPv6 {
		if r6, err := netwatch.PublicIP(ctx, cfg.IPv6Services, 4*time.Second, true); err == nil {
			fmt.Println("IPv6:   ", ui.IPWithCountry(r6.IP, geo.Country(ctx, r6.IP, 4*time.Second)))
		}
	}
	if cfg.RouteCheck {
		urls := procs.RouteURLs(procs.Targets(cfg))
		routes := netwatch.Routes(ctx, urls, 4*time.Second)
		for _, u := range urls {
			host := strings.TrimSuffix(strings.TrimPrefix(u, "https://"), "/cdn-cgi/trace")
			if rt, ok := routes[u]; ok {
				cc := rt.Country
				if cc == "" {
					cc = geo.Country(ctx, rt.IP, 4*time.Second)
				}
				fmt.Println("Route:  ", host, "->", ui.IPWithCountry(rt.IP, cc))
			} else {
				fmt.Println("Route:  ", host, "-> no answer")
			}
		}
	}
	s, err := app.ReadState()
	running := err == nil && processAlive(s.PID) && time.Since(s.Updated) < 24*time.Hour
	if !running {
		fmt.Println("Karnize: not running")
	} else {
		fmt.Println("Karnize:", s.Line)
		if len(s.Apps) > 0 {
			fmt.Println("Apps:   ", strings.Join(s.Apps, ", "))
		}
	}
	fmt.Println("Config: ", app.ConfigPath())
	return nil
}

func allow(cfg *config.Config, args []string) error {
	var what string
	switch {
	case len(args) == 0:
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		r, err := netwatch.PublicIP(ctx, cfg.IPServices, 4*time.Second, false)
		if err != nil {
			return errors.New("no internet - nothing to allow")
		}
		cfg.Allow.AddIP(r.IP)
		what = r.IP
		// With split routing the protected services see another address than the IP services.
		if cfg.RouteCheck {
			for _, rt := range netwatch.Routes(ctx, procs.RouteURLs(procs.Targets(cfg)), 4*time.Second) {
				if cfg.Allow.AddIP(rt.IP) {
					what += ", " + rt.IP
				}
			}
		}
		if r6, err := netwatch.PublicIP(ctx, cfg.IPv6Services, 4*time.Second, true); err == nil && cfg.CheckIPv6 {
			cfg.Allow.AddIP(r6.IP)
			what += ", " + r6.IP
		}
	case len(args[0]) == 2 && !strings.ContainsAny(args[0], ".:/"):
		cfg.Allow.AddCountry(args[0])
		what = strings.ToUpper(args[0])
	default:
		if _, err := config.ParseIPOrNet(args[0]); err != nil {
			return err
		}
		cfg.Allow.AddIP(args[0])
		what = args[0]
	}
	if err := config.Save(app.ConfigPath(), cfg); err != nil {
		return err
	}
	fmt.Println("allowed:", what)
	return nil
}

func selfUpdate() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	rel, err := update.Latest(ctx)
	if err != nil {
		return err
	}
	if !update.Newer(version, rel.Version()) {
		fmt.Println("karnize", version, "is the latest version")
		return nil
	}
	fmt.Println("installing", rel.Version(), "…")
	restart, err := update.Install(ctx, rel)
	if err != nil {
		return err
	}
	fmt.Println("installed", rel.Version())
	// A running instance still runs the old code: stop it politely (it un-freezes
	// apps on the way out) and start the new one.
	if s, err := app.ReadState(); err == nil && processAlive(s.PID) {
		if stopProcess(s.PID) {
			return restart()
		}
		fmt.Println("restart Karnize (Quit in the menu and open it again) to use it")
	}
	return nil
}

// openPanel shows the running Karnize's panel in a window (or the browser on Linux).
func openPanel() error {
	p, err := ui.ReadPanelInfo()
	if err != nil {
		return errors.New("Karnize is not running - start it first")
	}
	url := p.URL + "?t=" + p.Token
	if err := window.Open(url, "Karnize", ui.T("panel.close"), ui.T("panel.quit")); err != nil {
		return app.OpenURL(url)
	}
	return nil
}
