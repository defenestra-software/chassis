package gtk

import (
	"strings"

	kit "gitlab.com/defenestra-software/go-adw-kit"

	"defenestra.io/chassis/internal/core/domain"
)

var classDisplayNames = map[domain.DeviceClass]string{
	domain.DeviceClassGPU:            kit.Mark("Graphics Card"),
	domain.DeviceClassNetwork:        kit.Mark("Network Controller"),
	domain.DeviceClassStorage:        kit.Mark("Storage Controller"),
	domain.DeviceClassAudio:          kit.Mark("Audio Device"),
	domain.DeviceClassUSBController:  kit.Mark("USB Controller"),
	domain.DeviceClassBridge:         kit.Mark("System Device"),
	domain.DeviceClassInput:          kit.Mark("Input Device"),
	domain.DeviceClassGameController: kit.Mark("Game Controller"),
	domain.DeviceClassSerial:         kit.Mark("Serial Controller"),
	domain.DeviceClassWireless:       kit.Mark("Wireless Device"),
	domain.DeviceClassCamera:         kit.Mark("Camera"),
	domain.DeviceClassPrinter:        kit.Mark("Printer"),
	domain.DeviceClassHub:            kit.Mark("USB Hub"),
	domain.DeviceClassSecurity:       kit.Mark("Security Device"),
	domain.DeviceClassDisplay:        kit.Mark("Display"),
	domain.DeviceClassProcessor:      kit.Mark("Processor"),
	domain.DeviceClassSensor:         kit.Mark("Sensor"),
	domain.DeviceClassPower:          kit.Mark("Power Supply"),
	domain.DeviceClassLighting:       kit.Mark("Lighting Controller"),
	domain.DeviceClassMemory:         kit.Mark("Memory Module"),
	domain.DeviceClassPortable:       kit.Mark("Portable Device"),
	domain.DeviceClassVRHeadset:      kit.Mark("VR Headset"),
	domain.DeviceClassOther:          kit.Mark("Other"),
}

var typeDisplayNames = map[domain.DeviceType]string{
	domain.DeviceTypePCI:     "PCI",
	domain.DeviceTypeUSB:     "USB",
	domain.DeviceTypeStorage: kit.Mark("Storage"),
	domain.DeviceTypeUnknown: kit.Mark("Unknown"),
}

var capabilityLabels = map[string]string{
	"unbind": kit.Mark("Can be disabled"),
	"reset":  kit.Mark("Supports hardware reset"),
}

type categoryInfo struct {
	class       domain.DeviceClass
	displayName string
	iconName    string
	sortOrder   int
}

var categoryRegistry = []categoryInfo{
	{domain.DeviceClassProcessor, kit.Mark("Processors"), "computer-symbolic", 1},
	{domain.DeviceClassGPU, kit.Mark("Graphics"), "applications-graphics-symbolic", 2},
	{domain.DeviceClassDisplay, kit.Mark("Displays"), "video-single-display-symbolic", 3},
	{domain.DeviceClassNetwork, kit.Mark("Networking"), "network-transmit-receive-symbolic", 4},
	{domain.DeviceClassStorage, kit.Mark("Storage"), "drive-harddisk-symbolic", 5},
	{domain.DeviceClassAudio, kit.Mark("Audio"), "audio-card-symbolic", 6},
	{domain.DeviceClassUSBController, "USB", "drive-removable-media-symbolic", 7},
	{domain.DeviceClassInput, kit.Mark("Input Devices"), "input-keyboard-symbolic", 8},
	{domain.DeviceClassGameController, kit.Mark("Game Controllers"), "input-gaming-symbolic", 9},
	{domain.DeviceClassVRHeadset, kit.Mark("VR Headsets"), "video-display-symbolic", 10},
	{domain.DeviceClassCamera, kit.Mark("Cameras"), "camera-photo-symbolic", 11},
	{domain.DeviceClassMemory, kit.Mark("Memory"), "drive-harddisk-solidstate-symbolic", 12},
	{domain.DeviceClassSensor, kit.Mark("Sensors"), "applications-engineering-symbolic", 13},
	{domain.DeviceClassLighting, kit.Mark("Lighting"), "preferences-color-symbolic", 14},
	{domain.DeviceClassPower, kit.Mark("Power"), "battery-symbolic", 15},
	{domain.DeviceClassPrinter, kit.Mark("Printers"), "printer-symbolic", 16},
	{domain.DeviceClassPortable, kit.Mark("Portable Devices"), "phone-symbolic", 17},
	{domain.DeviceClassSecurity, kit.Mark("Security Devices"), "channel-secure-symbolic", 18},
	{domain.DeviceClassSerial, kit.Mark("Serial Devices"), "preferences-other-symbolic", 19},
	{domain.DeviceClassDebug, kit.Mark("Debug Devices"), "utilities-terminal-symbolic", 20},
	{domain.DeviceClassBridge, kit.Mark("System Devices"), "emblem-system-symbolic", 21},
	{domain.DeviceClassOther, kit.Mark("Other Devices"), "dialog-question-symbolic", 99},
}

var subsystemVendors = map[string]string{
	"1002": "AMD",
	"1043": "ASUS",
	"1458": "Gigabyte",
	"1462": "MSI",
	"10de": "NVIDIA",
	"1849": "ASRock",
	"196d": "Club 3D",
	"1682": "XFX",
	"1787": "Sapphire",
	"148c": "PowerColor",
	"174b": "Sapphire",
	"1da2": "Sapphire",
	"1092": "Diamond",
	"3842": "EVGA",
	"19da": "Zotac",
	"1569": "Palit",
	"1b4c": "Gainward",
	"10b0": "Gainward",
	"7377": "Colorful",
	"1af4": "QEMU/KVM",
	"15ad": "VMware",
	"80ee": "VirtualBox",
	"8086": "Intel",
	"1028": "Dell",
	"103c": "HP",
	"17aa": "Lenovo",
}

func getCategoryIcon(class domain.DeviceClass) string {
	for _, cat := range categoryRegistry {
		if cat.class == class {
			return cat.iconName
		}
	}
	return ""
}

func lookupSubsystemVendor(vendorID string) string {
	if name, ok := subsystemVendors[strings.ToLower(vendorID)]; ok {
		return name
	}
	return ""
}
