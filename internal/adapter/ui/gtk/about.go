package gtk

import (
	"defenestra.io/chassis/internal/shared"

	"github.com/diamondburned/gotk4-adwaita/pkg/adw"
	gtklib "github.com/diamondburned/gotk4/pkg/gtk/v4"
	kit "gitlab.com/defenestra-software/go-adw-kit"
)

func showAboutDialog(parent *gtklib.Window) {
	about := adw.NewAboutDialog()

	about.SetApplicationName("Chassis")
	about.SetApplicationIcon("io.defenestra.Chassis")
	about.SetVersion(shared.AppVersion())
	about.SetDeveloperName("Defenestra, LLC")
	about.SetCopyright("\u00a9 2026 Defenestra, LLC")
	about.SetWebsite("https://defenestra.io/products/chassis/")
	about.SetIssueURL("https://gitlab.com/defenestra-software/chassis/-/issues")
	about.SetLicenseType(gtklib.LicenseGPL30)
	about.SetComments(kit.T("Device Manager for Linux"))

	about.AddLink(kit.T("Wiki"), "https://wiki.defenestra.io/")

	about.SetDevelopers([]string{
		"Defenestra, LLC https://defenestra.io",
	})

	// translator-credits is the gettext convention for translator names.
	if credits := kit.T("translator-credits"); credits != "translator-credits" {
		about.SetTranslatorCredits(credits)
	}

	about.Present(parent)
}
