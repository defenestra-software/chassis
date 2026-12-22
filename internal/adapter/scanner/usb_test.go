package scanner

import (
	"os"
	"path/filepath"
	"testing"

	"defenestra.io/chassis/internal/core/domain"
)

type fakeUSBInterface struct {
	class    string
	subClass string
	label    string
	joystick string // path under the interface holding a js node
	mouse    string // path under the interface holding a mouse node
}

func writeFakeUSBDevice(t *testing.T, vendorID, productID, product string, ifaces []fakeUSBInterface) string {
	t.Helper()
	dev := filepath.Join(t.TempDir(), "1-1")
	write := func(path, content string) {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(dev, "idVendor"), vendorID)
	write(filepath.Join(dev, "idProduct"), productID)
	write(filepath.Join(dev, "product"), product)
	write(filepath.Join(dev, "bDeviceClass"), "00")
	for i, iface := range ifaces {
		dir := filepath.Join(dev, "1-1:1."+string(rune('0'+i)))
		write(filepath.Join(dir, "bInterfaceClass"), iface.class)
		write(filepath.Join(dir, "bInterfaceSubClass"), iface.subClass)
		if iface.label != "" {
			write(filepath.Join(dir, "interface"), iface.label)
		}
		if iface.joystick != "" {
			write(filepath.Join(dir, iface.joystick, "js0", "uevent"), "")
		}
		if iface.mouse != "" {
			write(filepath.Join(dir, iface.mouse, "mouse0", "uevent"), "")
		}
	}
	return dev
}

func TestUSBDeviceClassification(t *testing.T) {
	const (
		hidInput     = "0003:0000:0000.0001/input/input5"
		xpadJoystick = "input/input5"
	)

	tests := []struct {
		name               string
		vendorID           string
		productID          string
		product            string
		ifaces             []fakeUSBInterface
		wantClass          domain.DeviceClass
		wantName           string
		wantDebug          bool
		wantGameController bool
		wantMouse          bool
	}{
		{
			name:     "HID pad with audio interfaces",
			vendorID: "054c", productID: "0ce6", product: "DualSense Wireless Controller",
			ifaces: []fakeUSBInterface{
				{class: "01"}, {class: "01"}, {class: "03", joystick: hidInput},
			},
			wantClass: domain.DeviceClassGameController, wantName: "DualSense Wireless Controller",
			wantGameController: true,
		},
		{
			name:     "XInput pad before the driver binds",
			vendorID: "046d", productID: "c21d", product: "Gamepad F310",
			ifaces:    []fakeUSBInterface{{class: "ff", subClass: "5d"}},
			wantClass: domain.DeviceClassGameController, wantName: "Gamepad F310",
			wantGameController: true,
		},
		{
			name:     "keyboard with XInput mode stays a keyboard",
			vendorID: "31e3", productID: "1300", product: "WootingKB",
			ifaces: []fakeUSBInterface{
				{class: "03"}, {class: "ff", subClass: "5d", joystick: xpadJoystick},
			},
			wantClass: domain.DeviceClassInput, wantName: "Wooting 60HE",
			wantGameController: true,
		},
		{
			name:     "listed keyboard with a WebUSB interface",
			vendorID: "3297", productID: "1969", product: "Moonlander Mark I",
			ifaces:    []fakeUSBInterface{{class: "03"}, {class: "ff"}},
			wantClass: domain.DeviceClassInput, wantName: "ZSA Moonlander",
		},
		{
			name:     "listed controller with only a vendor interface",
			vendorID: "18d1", productID: "9400", product: "Stadia Controller rev. A",
			ifaces:    []fakeUSBInterface{{class: "ff"}},
			wantClass: domain.DeviceClassGameController, wantName: "Stadia Controller rev. A",
		},
		{
			name:     "listed controller whose joystick the Steam client took",
			vendorID: "28de", productID: "1302", product: "Steam Controller",
			ifaces:    []fakeUSBInterface{{class: "03", mouse: hidInput}},
			wantClass: domain.DeviceClassGameController, wantName: "Steam Controller",
			wantMouse: true,
		},
		{
			name:     "listed controller receiver with a serial port",
			vendorID: "28de", productID: "1304", product: "Steam Controller Puck",
			ifaces: []fakeUSBInterface{
				{class: "02"}, {class: "0a"}, {class: "03", mouse: hidInput}, {class: "03"},
			},
			wantClass: domain.DeviceClassGameController, wantName: "Steam Controller Puck",
			wantMouse: true,
		},
		{
			name:     "Arduino Leonardo is not a UPS",
			vendorID: "2341", productID: "8036", product: "Arduino Leonardo",
			ifaces:    []fakeUSBInterface{{class: "02"}, {class: "0a"}, {class: "03"}},
			wantClass: domain.DeviceClassInput, wantName: "Arduino Leonardo",
		},
		{
			name:     "listed UPS",
			vendorID: "051d", productID: "0002", product: "Back-UPS",
			ifaces:    []fakeUSBInterface{{class: "03"}},
			wantClass: domain.DeviceClassPower, wantName: "Back-UPS",
		},
		{
			name:     "listed RGB controller with a vendor interface",
			vendorID: "26ce", productID: "01a2", product: "LED Controller",
			ifaces:    []fakeUSBInterface{{class: "ff"}},
			wantClass: domain.DeviceClassLighting, wantName: "LED Controller",
		},
		{
			name:     "pid.codes joystick is not a security key",
			vendorID: "1209", productID: "4f54", product: "EdgeTX Radio",
			ifaces:    []fakeUSBInterface{{class: "03", joystick: hidInput}},
			wantClass: domain.DeviceClassGameController, wantName: "EdgeTX Radio",
			wantGameController: true,
		},
		{
			name:     "listed pid.codes security key",
			vendorID: "1209", productID: "beee", product: "Solo 2",
			ifaces:    []fakeUSBInterface{{class: "03"}},
			wantClass: domain.DeviceClassSecurity, wantName: "SoloKeys Solo 2",
		},
		{
			name:     "listed headset from a phone vendor",
			vendorID: "0bb4", productID: "2c87", product: "HTC Vive",
			ifaces:    []fakeUSBInterface{{class: "ff"}},
			wantClass: domain.DeviceClassVRHeadset, wantName: "HTC Vive",
		},
		{
			name:     "listed by interface string on a chip vendor's ID",
			vendorID: "345f", productID: "2109", product: "",
			ifaces: []fakeUSBInterface{
				{class: "0e", label: "Openterface"}, {class: "01", label: "OpenterfaceA"}, {class: "03"},
			},
			wantClass: domain.DeviceClassCamera, wantName: "Openterface Mini-KVM",
		},
		{
			name:     "same ID without the interface string",
			vendorID: "345f", productID: "2109", product: "USB Video",
			ifaces:    []fakeUSBInterface{{class: "0e"}, {class: "01"}, {class: "03"}},
			wantClass: domain.DeviceClassCamera, wantName: "USB Video",
		},
		{
			name:     "entry tied to a neighbour does not hold alone",
			vendorID: "1a86", productID: "fe0c", product: "USB Serial",
			ifaces:    []fakeUSBInterface{{class: "02"}, {class: "0a"}},
			wantClass: domain.DeviceClassSerial, wantName: "USB Serial",
		},
		{
			name:     "unlisted probe keeps its debug port",
			vendorID: "1366", productID: "0101", product: "J-Link",
			ifaces:    []fakeUSBInterface{{class: "ff"}},
			wantClass: domain.DeviceClassOther, wantName: "J-Link", wantDebug: true,
		},
	}

	s := NewGHWScanner("")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dev := writeFakeUSBDevice(t, tt.vendorID, tt.productID, tt.product, tt.ifaces)
			node := s.usbDeviceToNode(dev, "1-1")
			if node.Class != tt.wantClass {
				t.Errorf("class = %q, want %q", node.Class, tt.wantClass)
			}
			if node.Name != tt.wantName {
				t.Errorf("name = %q, want %q", node.Name, tt.wantName)
			}
			if node.HasDebugPort != tt.wantDebug {
				t.Errorf("HasDebugPort = %v, want %v", node.HasDebugPort, tt.wantDebug)
			}
			if node.HasMouse != tt.wantMouse {
				t.Errorf("HasMouse = %v, want %v", node.HasMouse, tt.wantMouse)
			}
			if node.HasGameController != tt.wantGameController {
				t.Errorf("HasGameController = %v, want %v", node.HasGameController, tt.wantGameController)
			}
		})
	}
}

func TestUSBEntryBesideListedDevice(t *testing.T) {
	tests := []struct {
		name         string
		captureLabel string
		wantName     string
	}{
		{name: "next to the listed device", captureLabel: "Openterface", wantName: "Openterface Mini-KVM Serial"},
		{name: "next to the same ID from another product", captureLabel: "", wantName: "wch.cn USB Serial"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			devices := filepath.Join(root, "sys/bus/usb/devices")
			write := func(path, content string) {
				path = filepath.Join(devices, path)
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(content+"\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			write("1-1/idVendor", "1a40")
			write("1-1/idProduct", "0101")
			write("1-1/bDeviceClass", "09")
			write("1-1.1/idVendor", "345f")
			write("1-1.1/idProduct", "2109")
			write("1-1.1/bDeviceClass", "ef")
			write("1-1.1/1-1.1:1.0/bInterfaceClass", "0e")
			write("1-1.1/1-1.1:1.0/interface", tt.captureLabel)
			write("1-1.2/idVendor", "1a86")
			write("1-1.2/idProduct", "fe0c")
			write("1-1.2/manufacturer", "wch.cn")
			write("1-1.2/product", "USB Serial")
			write("1-1.2/bDeviceClass", "02")

			usbRoot, err := NewGHWScanner(root).scanUSBDevices()
			if err != nil {
				t.Fatal(err)
			}
			if len(usbRoot.Children) != 1 {
				t.Fatalf("got %d top-level devices, want the hub", len(usbRoot.Children))
			}
			for _, child := range usbRoot.Children[0].Children {
				if child.ProductID == "fe0c" {
					if got := child.DisplayName(); got != tt.wantName {
						t.Errorf("display name = %q, want %q", got, tt.wantName)
					}
					return
				}
			}
			t.Fatal("serial device not under the hub")
		})
	}
}

func TestUSBSpeedLabelGen2x2(t *testing.T) {
	s := NewGHWScanner("")

	hub := filepath.Join(t.TempDir(), "usb2")
	if err := os.MkdirAll(hub, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, value := range map[string]string{"idVendor": "1d6b", "idProduct": "0003", "speed": "20000", "maxchild": "5"} {
		if err := os.WriteFile(filepath.Join(hub, name), []byte(value+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got, want := s.usbDeviceToNode(hub, "usb2").Name, "USB 3.2 Gen 2x2 Host Controller (5 ports)"; got != want {
		t.Errorf("root hub name = %q, want %q", got, want)
	}

	dev := writeFakeUSBDevice(t, "0781", "5591", "Drive", nil)
	if err := os.WriteFile(filepath.Join(dev, "speed"), []byte("20000\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, want := s.usbDeviceToNode(dev, "1-1").Product, "Drive · USB 3.2"; got != want {
		t.Errorf("device product = %q, want %q", got, want)
	}
}

func TestUSBLowSpeedAndSinglePort(t *testing.T) {
	s := NewGHWScanner("")

	dev := writeFakeUSBDevice(t, "046d", "c00e", "Mouse", nil)
	if err := os.WriteFile(filepath.Join(dev, "speed"), []byte("1.5\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, want := s.usbDeviceToNode(dev, "1-1").Product, "Mouse · USB 1.0"; got != want {
		t.Errorf("device product = %q, want %q", got, want)
	}

	hub := filepath.Join(t.TempDir(), "usb7")
	if err := os.MkdirAll(hub, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, value := range map[string]string{"idVendor": "1d6b", "idProduct": "0002", "speed": "480", "maxchild": "1"} {
		if err := os.WriteFile(filepath.Join(hub, name), []byte(value+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got, want := s.usbDeviceToNode(hub, "usb7").Name, "USB 2.0 Host Controller (1 port)"; got != want {
		t.Errorf("root hub name = %q, want %q", got, want)
	}
}
