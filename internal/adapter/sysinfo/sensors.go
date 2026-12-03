package sysinfo

import (
	"fmt"
	"gitlab.com/defenestra-software/go-adw-kit/i18n"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	flatpak "gitlab.com/defenestra-software/go-flatbridge"

	"defenestra.io/chassis/internal/core/domain"
)

func (s *Scanner) ScanSensors() []*domain.DeviceNode {
	var nodes []*domain.DeviceNode

	hwmonPath := flatpak.HostPath("/sys/class/hwmon")
	entries, err := os.ReadDir(hwmonPath)
	if err != nil {
		return nil
	}

	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), "hwmon") {
			continue
		}
		chipPath := filepath.Join(hwmonPath, entry.Name())
		node := s.scanHWMonChip(chipPath, entry.Name())
		if node != nil {
			nodes = append(nodes, node)
		}
	}

	s.logger.Debug("scanned sensors", "count", len(nodes))
	return nodes
}

var hwmonFriendlyNames = map[string]string{
	"k10temp":          i18n.Mark("CPU Temperature"),
	"zenpower":         i18n.Mark("CPU Temperature"),
	"coretemp":         i18n.Mark("CPU Temperature"),
	"acpitz":           i18n.Mark("ACPI Thermal Zone"),
	"amdgpu":           i18n.Mark("GPU Temperature"),
	"nouveau":          i18n.Mark("GPU Temperature"),
	"iwlwifi_1":        i18n.Mark("WiFi Temperature"),
	"nvme":             i18n.Mark("NVMe Temperature"),
	"it87":             i18n.Mark("Motherboard Sensors"),
	"nct6775":          i18n.Mark("Motherboard Sensors"),
	"nct6776":          i18n.Mark("Motherboard Sensors"),
	"nct6779":          i18n.Mark("Motherboard Sensors"),
	"nct6791":          i18n.Mark("Motherboard Sensors"),
	"nct6792":          i18n.Mark("Motherboard Sensors"),
	"nct6795":          i18n.Mark("Motherboard Sensors"),
	"nct6796":          i18n.Mark("Motherboard Sensors"),
	"nct6798":          i18n.Mark("Motherboard Sensors"),
	"asus_wmi_sensors": i18n.Mark("ASUS Sensors"),
	"gigabyte_wmi":     i18n.Mark("Gigabyte Sensors"),
	"Gigabyte_wmi":     i18n.Mark("Gigabyte Sensors"),
	"asus-ec-sensors":  i18n.Mark("ASUS EC Sensors"),
	"nzxt-smart2":      "NZXT Smart Device",
	"r8169":            i18n.Mark("Ethernet Temperature"),
	"igb":              i18n.Mark("Ethernet Temperature"),
	"iwlwifi":          i18n.Mark("WiFi Temperature"),
	"mt7921_phy0":      i18n.Mark("WiFi Temperature"),
	"rtw89_phy0":       i18n.Mark("WiFi Temperature"),
	"zenergy":          i18n.Mark("CPU Energy Monitor"),
}

func (s *Scanner) scanHWMonChip(chipPath, hwmonName string) *domain.DeviceNode {
	chipName := readFile(filepath.Join(chipPath, "name"))
	if chipName == "" {
		return nil
	}

	displayName := chipName
	if friendly, ok := hwmonFriendlyNames[chipName]; ok {
		displayName = friendly
	} else {
		chipLower := strings.ToLower(chipName)
		for key, friendly := range hwmonFriendlyNames {
			if strings.HasPrefix(chipLower, strings.ToLower(key)) {
				displayName = friendly
				break
			}
		}
	}

	if strings.HasPrefix(chipName, "hidpp_battery") || strings.HasPrefix(chipName, "BAT") {
		return nil
	}

	deviceLink := filepath.Join(chipPath, "device")
	deviceDesc := ""
	if resolved, err := filepath.EvalSymlinks(deviceLink); err == nil {
		devName := filepath.Base(resolved)
		if devName != "" && devName != chipName {
			deviceDesc = devName
		}
	}

	if deviceDesc != "" {
		switch displayName {
		case "GPU Temperature":
			displayName = fmt.Sprintf("GPU Temperature (%s)", deviceDesc)
		case "NVMe Temperature":
			displayName = fmt.Sprintf("NVMe Temperature (%s)", deviceDesc)
		case chipName:
			displayName = fmt.Sprintf("%s (%s)", chipName, deviceDesc)
		}
	}

	var sensors []*domain.SensorInfo
	sensors = append(sensors, s.readTempSensors(chipPath, chipName)...)
	sensors = append(sensors, s.readFanSensors(chipPath, chipName)...)
	sensors = append(sensors, s.readVoltageSensors(chipPath, chipName)...)
	sensors = append(sensors, s.readPowerSensors(chipPath, chipName)...)

	if len(sensors) == 0 {
		return nil
	}

	var subtitleParts []string
	for _, sensor := range sensors {
		if sensor.Type == "temperature" {
			subtitleParts = append(subtitleParts, fmt.Sprintf("%s: %s", domain.T(sensor.Label), sensor.FormattedValue()))
			if len(subtitleParts) >= 2 {
				break // Show max 2 temp readings in subtitle
			}
		}
	}
	if len(subtitleParts) == 0 {
		for _, sensor := range sensors {
			subtitleParts = append(subtitleParts, fmt.Sprintf("%s: %s", domain.T(sensor.Label), sensor.FormattedValue()))
			if len(subtitleParts) >= 2 {
				break
			}
		}
	}
	subtitle := strings.Join(subtitleParts, " · ")

	node := &domain.DeviceNode{
		ID:             "sensor:" + hwmonName,
		Name:           displayName,
		Driver:         deviceDesc,
		Product:        subtitle,
		Type:           domain.DeviceTypeUnknown,
		Class:          domain.DeviceClassSensor,
		Path:           chipPath,
		SensorReadings: sensors,
		IOMMUGroup:     -1,
		Children:       make([]*domain.DeviceNode, 0),
	}

	return node
}

func (s *Scanner) readTempSensors(chipPath, chipName string) []*domain.SensorInfo {
	var sensors []*domain.SensorInfo
	for i := 1; i <= 20; i++ {
		inputFile := filepath.Join(chipPath, fmt.Sprintf("temp%d_input", i))
		valStr := readFile(inputFile)
		if valStr == "" {
			break
		}
		millideg, err := strconv.ParseFloat(valStr, 64)
		if err != nil {
			continue
		}

		sensor := &domain.SensorInfo{
			Name:       chipName,
			Type:       "temperature",
			Value:      millideg / 1000,
			HWMonPath:  inputFile,
			DeviceName: chipName,
		}

		sensor.Label = readFile(filepath.Join(chipPath, fmt.Sprintf("temp%d_label", i)))
		if sensor.Label == "" {
			sensor.Label = fmt.Sprintf(domain.T("Sensor %d"), i)
		}

		if v := readFile(filepath.Join(chipPath, fmt.Sprintf("temp%d_crit", i))); v != "" {
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				sensor.Critical = f / 1000
			}
		}
		if v := readFile(filepath.Join(chipPath, fmt.Sprintf("temp%d_max", i))); v != "" {
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				sensor.Max = f / 1000
			}
		}

		sensors = append(sensors, sensor)
	}
	return sensors
}

func (s *Scanner) readFanSensors(chipPath, chipName string) []*domain.SensorInfo {
	var sensors []*domain.SensorInfo
	for i := 1; i <= 10; i++ {
		inputFile := filepath.Join(chipPath, fmt.Sprintf("fan%d_input", i))
		valStr := readFile(inputFile)
		if valStr == "" {
			break
		}
		rpm, err := strconv.ParseFloat(valStr, 64)
		if err != nil {
			continue
		}

		sensor := &domain.SensorInfo{
			Name:       chipName,
			Type:       "fan",
			Value:      rpm,
			HWMonPath:  inputFile,
			DeviceName: chipName,
		}
		sensor.Label = readFile(filepath.Join(chipPath, fmt.Sprintf("fan%d_label", i)))
		if sensor.Label == "" {
			sensor.Label = fmt.Sprintf(domain.T("Fan %d"), i)
		}

		sensors = append(sensors, sensor)
	}
	return sensors
}

func (s *Scanner) readVoltageSensors(chipPath, chipName string) []*domain.SensorInfo {
	var sensors []*domain.SensorInfo
	for i := 0; i <= 15; i++ {
		inputFile := filepath.Join(chipPath, fmt.Sprintf("in%d_input", i))
		valStr := readFile(inputFile)
		if valStr == "" {
			if i > 0 {
				break
			}
			continue
		}
		millivolts, err := strconv.ParseFloat(valStr, 64)
		if err != nil {
			continue
		}

		sensor := &domain.SensorInfo{
			Name:       chipName,
			Type:       "voltage",
			Value:      millivolts / 1000,
			HWMonPath:  inputFile,
			DeviceName: chipName,
		}
		sensor.Label = readFile(filepath.Join(chipPath, fmt.Sprintf("in%d_label", i)))
		if sensor.Label == "" {
			sensor.Label = fmt.Sprintf(domain.T("Voltage %d"), i)
		}

		sensors = append(sensors, sensor)
	}
	return sensors
}

func (s *Scanner) readPowerSensors(chipPath, chipName string) []*domain.SensorInfo {
	var sensors []*domain.SensorInfo
	for i := 1; i <= 5; i++ {
		inputFile := filepath.Join(chipPath, fmt.Sprintf("power%d_input", i))
		valStr := readFile(inputFile)
		if valStr == "" {
			break
		}
		microwatts, err := strconv.ParseFloat(valStr, 64)
		if err != nil {
			continue
		}

		sensor := &domain.SensorInfo{
			Name:       chipName,
			Type:       "power",
			Value:      microwatts / 1000000, // Convert to watts
			HWMonPath:  inputFile,
			DeviceName: chipName,
		}
		sensor.Label = readFile(filepath.Join(chipPath, fmt.Sprintf("power%d_label", i)))
		if sensor.Label == "" {
			sensor.Label = fmt.Sprintf(domain.T("Power %d"), i)
		}

		sensors = append(sensors, sensor)
	}
	return sensors
}
