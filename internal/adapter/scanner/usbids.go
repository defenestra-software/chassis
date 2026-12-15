package scanner

import (
	"encoding/json"

	"defenestra.io/chassis/assets"
	"defenestra.io/chassis/internal/core/domain"
)

type usbDeviceEntry struct {
	Name  string             `json:"name"`
	Class domain.DeviceClass `json:"class"`
	// The USB manufacturer string may name the chip maker.
	Vendor string `json:"vendor"`

	// The interface string distinguishes products that share a VID:PID.
	Interface string `json:"interface"`
	// Beside requires a matching device (vvvv:pppp) on the same hub.
	Beside string `json:"beside"`
}

var usbDeviceDB = loadUSBDeviceDB(assets.USBIDsJSON)

func loadUSBDeviceDB(data []byte) map[string]map[string]usbDeviceEntry {
	var db map[string]map[string]usbDeviceEntry
	if err := json.Unmarshal(data, &db); err != nil {
		return nil
	}
	return db
}

// lookupUSBDevice expects lowercase hex IDs, as sysfs reports them.
func lookupUSBDevice(vendorID, productID string) (usbDeviceEntry, bool) {
	entry, ok := usbDeviceDB[vendorID][productID]
	return entry, ok
}
