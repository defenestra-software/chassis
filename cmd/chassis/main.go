package main

import (
	"log/slog"
	"os"

	kit "gitlab.com/defenestra-software/go-adw-kit"
	flatpak "gitlab.com/defenestra-software/go-flatbridge"

	"defenestra.io/chassis/internal/adapter/config"
	"defenestra.io/chassis/internal/adapter/ui/common"
	gtkui "defenestra.io/chassis/internal/adapter/ui/gtk"
	"defenestra.io/chassis/internal/core/domain"
	"defenestra.io/chassis/internal/setup"
)

const textDomain = "chassis"

// The Flatpak build overrides localeDirDefault via ldflags.
var localeDirDefault = "/usr/share/locale"

func localeDir() string {
	if dir := os.Getenv("CHASSIS_LOCALEDIR"); dir != "" {
		return dir
	}
	return localeDirDefault
}

func main() {
	// Widgets resolve translations during construction.
	if err := kit.InitLocale(textDomain, localeDir()); err != nil {
		slog.Warn("translations unavailable, continuing in English", "error", err)
	}
	domain.SetTranslator(kit.T, kit.TN)

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--setup":
			os.Exit(gtkui.RunSetup())
		case "--check":
			os.Exit(checkDaemon())
		case "--check-skip-setup":
			os.Exit(checkSkipSetup())
		}
	}

	slog.Info("starting chassis")

	app := common.NewApp()
	defer app.Cleanup()

	ui := gtkui.NewGtkUI()
	app.WireUI(ui)

	if err := ui.Run(); err != nil {
		slog.Error("ui error", "error", err)
		os.Exit(1)
	}

	slog.Info("chassis exiting")
}

// checkDaemon returns 0 if running, 1 otherwise. Native installs ship the
// daemon as a D-Bus-activated systemd unit, so there is nothing to install.
func checkDaemon() int {
	if !flatpak.InFlatpakEnvironment() {
		return 0
	}
	info := setup.CheckService()
	if info.Status == setup.ServiceRunning {
		return 0
	}
	return 1
}

// checkSkipSetup is Flatpak-only; outside Flatpak there is no setup to skip.
func checkSkipSetup() int {
	if !flatpak.InFlatpakEnvironment() {
		return 0
	}
	cfg, err := config.Load()
	if err != nil {
		return 1
	}
	if cfg.SkipSetup {
		return 0
	}
	return 1
}
