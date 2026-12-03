package gtk

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"defenestra.io/chassis/internal/core/domain"

	"github.com/diamondburned/gotk4-adwaita/pkg/adw"
	"github.com/diamondburned/gotk4/pkg/core/glib"
	"github.com/diamondburned/gotk4/pkg/gio/v2"
	glib2 "github.com/diamondburned/gotk4/pkg/glib/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	kit "gitlab.com/defenestra-software/go-adw-kit"
	flatpak "gitlab.com/defenestra-software/go-flatbridge"
)

func (g *GtkUI) buildActionButtons(node *domain.DeviceNode) gtk.Widgetter {
	buttonBox := gtk.NewBox(gtk.OrientationHorizontal, 12)
	buttonBox.SetHAlign(gtk.AlignCenter)
	buttonBox.SetMarginTop(12)

	if node.Driver != "" {
		disableBtn := gtk.NewButtonWithLabel(kit.T("Disable"))
		disableBtn.AddCSSClass("destructive-action")
		disableBtn.SetTooltipText(kit.T("Detach the driver and disable this device"))
		deviceID := node.ID
		name := displayName(node)
		driver := node.Driver
		disableBtn.ConnectClicked(func() {
			g.confirmAction(kit.T("Disable Device"),
				fmt.Sprintf(kit.T("This will disable %q by detaching its driver (%s).\n\nThe device will stop functioning until re-enabled."), name, driver),
				func() { g.doAction(deviceID, "disable") })
		})
		buttonBox.Append(disableBtn)
	} else {
		enableBtn := gtk.NewButtonWithLabel(kit.T("Enable"))
		enableBtn.AddCSSClass("suggested-action")
		enableBtn.SetTooltipText(kit.T("Restore the default driver"))
		deviceID := node.ID
		name := displayName(node)
		enableBtn.ConnectClicked(func() {
			g.confirmAction(kit.T("Enable Device"),
				fmt.Sprintf(kit.T("This will enable %q by loading the appropriate driver."), name),
				func() { g.doAction(deviceID, "enable") })
		})
		buttonBox.Append(enableBtn)
	}

	changeBtn := gtk.NewButtonWithLabel(kit.T("Change Driver"))
	changeBtn.SetTooltipText(kit.T("Bind a specific driver to this device"))
	nodeCopy := node
	changeBtn.ConnectClicked(func() { g.showChangeDriverDialog(nodeCopy) })
	buttonBox.Append(changeBtn)

	return buttonBox
}

func (g *GtkUI) confirmAction(title, message string, action func()) {
	dialog := adw.NewMessageDialog(&g.window.Window, title, message)
	dialog.AddResponse("cancel", kit.T("Cancel"))
	dialog.AddResponse("confirm", kit.T("Confirm"))
	dialog.SetResponseAppearance("confirm", adw.ResponseDestructive)
	dialog.SetDefaultResponse("cancel")
	dialog.SetCloseResponse("cancel")

	dialog.ConnectResponse(func(response string) {
		if response == "confirm" {
			action()
		}
	})
	dialog.Show()
}

func (g *GtkUI) doAction(deviceID, action string) {
	if g.onAction == nil {
		return
	}

	g.ShowProgress(progressMessage(action))
	go func() {
		err := g.onAction(deviceID, action)
		if err != nil {
			g.HideProgress()
			g.ShowError(err)
			return
		}
		if g.onRefresh != nil {
			g.onRefresh()
			g.refreshDetailPage(deviceID)
		}
		g.HideProgress()
		g.showToast(completionMessage(action))
	}()
}

func (g *GtkUI) showToast(message string) {
	glib.IdleAdd(func() {
		toast := adw.NewToast(message)
		toast.SetTimeout(2)
		g.toast.AddToast(toast)
	})
}

func progressMessage(action string) string {
	switch action {
	case "disable":
		return kit.T("Disabling device…")
	case "enable":
		return kit.T("Enabling device…")
	default:
		return kit.T("Working…")
	}
}

func completionMessage(action string) string {
	switch {
	case action == "disable":
		return kit.T("Device disabled")
	case action == "enable":
		return kit.T("Device enabled")
	case strings.HasPrefix(action, "bind:"):
		return kit.T("Driver bound")
	default:
		return kit.T("Done")
	}
}

func (g *GtkUI) refreshDetailPage(deviceID string) {
	g.mu.RLock()
	node, ok := g.deviceMap[deviceID]
	g.mu.RUnlock()
	if !ok {
		return
	}

	glib.IdleAdd(func() {
		visible := g.navView.VisiblePage()
		if visible == nil || visible.Tag() != deviceID {
			return // user navigated away; leave their current page alone
		}
		g.navView.Pop()
		g.showDeviceDetail(node)
	})
}

func (g *GtkUI) showChangeDriverDialog(node *domain.DeviceNode) {
	dialog := adw.NewMessageDialog(&g.window.Window, kit.T("Change Driver"),
		fmt.Sprintf(kit.T("Enter the driver name to bind to %q.\n\nThe current driver will be unbound first."), displayName(node)))

	dialog.AddResponse("cancel", kit.T("Cancel"))
	dialog.AddResponse("apply", kit.T("Apply"))
	dialog.SetResponseAppearance("apply", adw.ResponseSuggested)
	dialog.SetDefaultResponse("cancel")
	dialog.SetCloseResponse("cancel")

	entry := gtk.NewEntry()
	entry.SetPlaceholderText(kit.T("e.g. r8169, nvidia, nouveau"))
	if node.Driver != "" {
		entry.SetText(node.Driver)
	}
	entry.SetMarginStart(24)
	entry.SetMarginEnd(24)
	entry.SetMarginTop(12)
	dialog.SetExtraChild(entry)

	deviceID := node.ID
	currentDriver := node.Driver
	dialog.ConnectResponse(func(response string) {
		if response != "apply" {
			return
		}
		driverName := strings.TrimSpace(entry.Text())
		if driverName == "" {
			return
		}

		g.ShowProgress(fmt.Sprintf(kit.T("Changing driver to %s…"), driverName))
		go func() {
			if currentDriver != "" {
				if err := g.onAction(deviceID, "disable"); err != nil {
					g.HideProgress()
					g.ShowError(err)
					return
				}
			}
			err := g.onAction(deviceID, "bind:"+driverName)
			if g.onRefresh != nil {
				g.onRefresh()
				g.refreshDetailPage(deviceID)
			}
			g.HideProgress()
			if err != nil {
				g.ShowError(err)
				return
			}
			g.showToast(fmt.Sprintf(kit.T("Driver changed to %s"), driverName))
		}()
	})
	dialog.Show()
}

func (g *GtkUI) saveVBIOS(pciAddress string) {
	if g.onAction == nil {
		return
	}

	dialog := gtk.NewFileDialog()
	dialog.SetTitle(kit.T("Save VBIOS ROM"))
	filename := fmt.Sprintf("vbios_%s.rom", strings.ReplaceAll(pciAddress, ":", "-"))
	dialog.SetInitialName(filename)

	dialog.Save(context.Background(), &g.window.Window, func(result gio.AsyncResulter) {
		file, err := dialog.SaveFinish(result)
		if err != nil || file == nil {
			return // user cancelled or error
		}

		destPath := file.Path()
		if destPath == "" {
			return
		}

		toast := adw.NewToast(kit.T("Reading VBIOS ROM…"))
		toast.SetTimeout(2)
		g.toast.AddToast(toast)

		go func() {
			err := g.onAction(fmt.Sprintf("pci:%s", pciAddress), "dump-vbios:"+destPath)
			if err != nil {
				g.ShowError(err)
			} else {
				glib.IdleAdd(func() {
					done := adw.NewToast(fmt.Sprintf(kit.T("VBIOS saved to %s"), destPath))
					done.SetTimeout(3)
					g.toast.AddToast(done)
				})
			}
		}()
	})
}

func (g *GtkUI) buildAppMenu() gio.MenuModeller {
	menu := gio.NewMenu()

	deviceSection := gio.NewMenu()
	deviceSection.Append(kit.T("Rescan Devices"), "win.rescan")
	menu.AppendSection("", deviceSection)

	if flatpak.InFlatpakEnvironment() {
		setupSection := gio.NewMenu()
		setupSection.Append(kit.T("Setup Service…"), "win.setup")
		menu.AppendSection("", setupSection)
	}

	helpSection := gio.NewMenu()
	helpSection.Append(kit.T("Keyboard Shortcuts"), "win.shortcuts")
	helpSection.Append(kit.T("Wiki"), "win.wiki")
	helpSection.Append(kit.T("About"), "win.about")
	menu.AppendSection("", helpSection)

	g.registerAction("rescan", func() {
		if g.onRefresh != nil {
			go func() {
				_ = g.onRefresh()
			}()
		}
	})
	g.registerAction("shortcuts", func() {
		showShortcutsDialog(&g.window.Window)
	})
	g.registerAction("setup", func() {
		go func() {
			exe, err := os.Executable()
			if err != nil {
				return
			}
			cmd := exec.Command(exe, "--setup")
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			if err := cmd.Run(); err == nil {
				glib.IdleAdd(func() {
					toast := adw.NewToast(kit.T("Service installed. Restart Chassis for full functionality."))
					toast.SetTimeout(0)
					g.toast.AddToast(toast)
				})
			}
		}()
	})
	g.registerAction("about", func() {
		showAboutDialog(&g.window.Window)
	})
	g.registerAction("wiki", func() {
		gtk.ShowURI(nil, "https://wiki.defenestra.io/", 0)
	})
	g.registerAction("quit", func() {
		g.window.Close()
	})
	g.registerAction("search", func() {
		if g.searchBtn != nil {
			g.searchBtn.SetActive(!g.searchBtn.Active())
		}
	})

	g.app.SetAccelsForAction("win.shortcuts", []string{"<Control>question"})
	g.app.SetAccelsForAction("win.quit", []string{"<Control>q"})
	g.app.SetAccelsForAction("win.search", []string{"<Control>f"})
	g.app.SetAccelsForAction("win.rescan", []string{"F5", "<Control>r"})

	return menu
}

func (g *GtkUI) registerAction(name string, cb func()) {
	action := gio.NewSimpleAction(name, nil)
	action.ConnectActivate(func(_ *glib2.Variant) {
		cb()
	})
	g.window.AddAction(action)
}

func (g *GtkUI) navigateToDisplayByConnector(cardIndex int, connectorName string) {
	g.mu.RLock()

	cardPrefix := fmt.Sprintf("display:card%d-", cardIndex)

	parts := strings.Split(connectorName, "-")
	connIdx := ""
	if len(parts) > 0 {
		connIdx = parts[len(parts)-1]
	}

	connTypePrefix := ""
	if len(parts) > 0 {
		connTypePrefix = strings.ToUpper(parts[0])
	}

	for id, node := range g.deviceMap {
		if !strings.HasPrefix(id, cardPrefix) {
			continue
		}
		if node.DisplayInfo == nil {
			continue
		}
		if node.DisplayInfo.ConnectorIndex == connIdx &&
			strings.HasPrefix(strings.ToUpper(node.DisplayInfo.ConnectorType), connTypePrefix) {
			g.mu.RUnlock()
			g.showDeviceDetail(node)
			return
		}
	}
	g.mu.RUnlock()
}

func (g *GtkUI) navigateToDevice(deviceID string) {
	g.mu.RLock()
	device, ok := g.deviceMap[deviceID]
	g.mu.RUnlock()

	if ok {
		g.showDeviceDetail(device)
	}
}

func (g *GtkUI) navigateToGPUByCard(cardIndex string) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	for _, node := range g.deviceMap {
		if node.GPUInfo != nil && fmt.Sprintf("%d", node.GPUInfo.CardIndex) == cardIndex {
			g.mu.RUnlock()
			g.showDeviceDetail(node)
			g.mu.RLock()
			return
		}
	}
}

func (g *GtkUI) getIconName(node *domain.DeviceNode) string {
	switch node.Class {
	case domain.DeviceClassGPU:
		return "applications-graphics-symbolic"
	case domain.DeviceClassNetwork:
		return "network-wired-symbolic"
	case domain.DeviceClassStorage:
		return "drive-harddisk-symbolic"
	case domain.DeviceClassAudio:
		return "audio-card-symbolic"
	case domain.DeviceClassUSBController:
		return "drive-removable-media-symbolic"
	case domain.DeviceClassHub:
		return "network-server-symbolic"
	case domain.DeviceClassInput:
		return g.getInputIcon(node)
	case domain.DeviceClassGameController:
		return "input-gaming-symbolic"
	case domain.DeviceClassVRHeadset:
		return "video-display-symbolic"
	case domain.DeviceClassWireless:
		return "network-wireless-symbolic"
	case domain.DeviceClassCamera:
		return "camera-photo-symbolic"
	case domain.DeviceClassBridge:
		return "emblem-system-symbolic"
	case domain.DeviceClassSecurity:
		return "channel-secure-symbolic"
	case domain.DeviceClassDisplay:
		return "video-single-display-symbolic"
	case domain.DeviceClassProcessor:
		return "computer-symbolic"
	case domain.DeviceClassSensor:
		return "applications-engineering-symbolic"
	case domain.DeviceClassMemory:
		return "drive-harddisk-solidstate-symbolic"
	case domain.DeviceClassPortable:
		return "phone-symbolic"
	case domain.DeviceClassPower:
		return "battery-symbolic"
	case domain.DeviceClassLighting:
		return "preferences-color-symbolic"
	}
	switch node.Type {
	case domain.DeviceTypePCI:
		return "computer-symbolic"
	case domain.DeviceTypeUSB:
		return "drive-removable-media-symbolic"
	}
	return "dialog-question-symbolic"
}

func (g *GtkUI) getInputIcon(node *domain.DeviceNode) string {
	nameLower := strings.ToLower(node.Name)
	driverLower := strings.ToLower(node.Driver)

	if strings.Contains(nameLower, "controller") ||
		strings.Contains(nameLower, "gamepad") ||
		strings.Contains(nameLower, "joystick") ||
		strings.Contains(nameLower, "stadia") ||
		strings.Contains(nameLower, "dualshock") ||
		strings.Contains(nameLower, "dualsense") ||
		strings.Contains(nameLower, "xbox") ||
		driverLower == "stadia" ||
		driverLower == "xpad" ||
		driverLower == "sony" ||
		driverLower == "nintendo" {
		return "input-gaming-symbolic"
	}

	if strings.Contains(nameLower, "mouse") ||
		strings.Contains(nameLower, "trackball") ||
		strings.Contains(nameLower, "touchpad") ||
		strings.Contains(nameLower, "triathlon") ||
		strings.Contains(nameLower, "m720") ||
		strings.Contains(nameLower, "m590") ||
		strings.Contains(nameLower, "mx master") ||
		strings.Contains(nameLower, "mx anywhere") {
		return "input-mouse-symbolic"
	}

	return "input-keyboard-symbolic"
}
