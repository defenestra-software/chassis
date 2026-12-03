//go:build linux

package gtk

import (
	"time"

	kit "gitlab.com/defenestra-software/go-adw-kit"

	"defenestra.io/chassis/internal/adapter/config"
	"defenestra.io/chassis/internal/setup"
)

func RunSetup() int {
	optional := false

	return kit.RunSetup(kit.SetupConfig{
		AppID:              "io.defenestra.Chassis.Setup",
		Title:              kit.T("Chassis Setup"),
		WelcomeIcon:        "system-run-symbolic",
		WelcomeTitle:       kit.T("Welcome to Chassis"),
		WelcomeDescription: kit.T("An optional system service enables driver management for your devices."),
		GroupTitle:         kit.T("Optional Service"),
		OnSkip: func() {
			config.SaveSkipSetup(true)
		},
		Services: []kit.ServiceRowConfig{
			{
				Title:    kit.T("System Service"),
				Subtitle: kit.T("Enables driver binding, unbinding, and module management"),
				Required: &optional,
				Callbacks: kit.ServiceCallbacks{
					Check: func() kit.ServiceStatus {
						info := setup.CheckService()
						switch info.Status {
						case setup.ServiceRunning:
							return kit.ServiceRunning
						case setup.ServiceInstalled:
							return kit.ServiceInstalled
						default:
							return kit.ServiceNotInstalled
						}
					},
					Action: func() (string, error) {
						return setup.InstallService()
					},
					WaitReady: func() error {
						return setup.WaitForService(15 * time.Second)
					},
				},
			},
		},
	})
}
