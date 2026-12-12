package bambulan

import (
	_ "embed"
	"encoding/json/v2"
	"log/slog"
	"strings"
	"sync"
)

//go:embed printer_capabilities.json
var printerCapabilitiesJSON []byte

// printerCapabilitiesMap is the cached map of capabilities
var (
	printerCapabilitiesMap map[string]PrinterCapability
	aliasCapabilitiesMap   map[string]PrinterCapability
	capabilitiesOnce       sync.Once
)

// PrinterCapability defines the supported features and limitations for a specific printer model.
type PrinterCapability struct {
	DisplayName             string `json:"display_name"`
	MaxNozzleTemp           int    `json:"max_nozzle_temp"`
	MaxBedTemp              int    `json:"max_bed_temp"`
	HasChamberFan           bool   `json:"has_chamber_fan"`
	HasAuxFan               bool   `json:"has_aux_fan"`
	HasAMSHumidity          bool   `json:"has_ams_humidity"`
	HasAMSCapacityReporting bool   `json:"has_ams_capacity_reporting"`
	HasTimelapse            bool   `json:"has_timelapse"`
	HasBedLeveling          bool   `json:"has_bed_leveling"`
	HasChamberHeater        bool   `json:"has_chamber_heater"`
	HasChamberTemp          bool   `json:"has_chamber_temp"`
	MinChamberTemp          int    `json:"min_chamber_temp"`
	MaxChamberTemp          int    `json:"max_chamber_temp"`
	NumExtruders            int    `json:"num_extruders"`
}

var defaultPrinterCapability = PrinterCapability{
	DisplayName:             "Bambu Lab Printer",
	MaxNozzleTemp:           300,
	MaxBedTemp:              100,
	HasChamberFan:           true,
	HasAuxFan:               true,
	HasAMSHumidity:          true,
	HasAMSCapacityReporting: true,
	HasTimelapse:            true,
	HasBedLeveling:          true,
}

// InferModelFromSerial returns the model ID (e.g. "C12", "BL-P001") based on the 3-character serial number prefix.
// Prefixes follow the official Bambu Lab serial number scheme (https://wiki.bambulab.com/en/general/find-sn).
func InferModelFromSerial(serial string) string {
	if len(serial) < 3 {
		return ""
	}
	prefix := strings.ToUpper(serial[:3])
	switch prefix {
	case "00M", "00W":
		return "BL-P001" // X1C
	case "001":
		return "BL-P002" // X1
	case "03W":
		return "C13" // X1E
	case "01P", "01C":
		return "C12" // P1S
	case "01S":
		return "C11" // P1P
	case "22E":
		return "N7" // P2S
	case "331":
		return "N11" // P3C
	case "030", "03N":
		return "N1" // A1 mini
	case "039", "01N":
		return "N2S" // A1
	case "26A":
		return "N9" // A2L
	case "20P":
		return "N6" // X2D
	case "093":
		return "O1S" // H2S
	case "094":
		return "O1D" // H2D
	case "239":
		return "O1E" // H2D Pro
	case "31B":
		return "O1C" // H2C
	case "32X":
		return "N10" // H3C
	default:
		return ""
	}
}

func normalizeModelKey(s string) string {
	s = strings.ToLower(s)
	s = strings.TrimPrefix(s, "bambu lab ")
	s = strings.TrimPrefix(s, "bambu ")
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "-", "")
	s = strings.ReplaceAll(s, "_", "")
	return s
}

// CapabilitiesForModel returns the capabilities for the given printer model ID, model name, or serial number.
//
// If the model ID is unknown or empty, this function returns a default PrinterCapability struct with
// common enclosed printer capabilities (enabling fan and temp controls).
func CapabilitiesForModel(modelID string) PrinterCapability {
	ensureCapabilitiesLoaded()
	if modelID == "" {
		return defaultPrinterCapability
	}

	// 1. Direct lookup
	if capabilities, ok := printerCapabilitiesMap[modelID]; ok {
		return capabilities
	}

	// 2. Normalized alias lookup
	normKey := normalizeModelKey(modelID)
	if capabilities, ok := aliasCapabilitiesMap[normKey]; ok {
		return capabilities
	}

	// 3. Serial prefix lookup
	if inferredModel := InferModelFromSerial(modelID); inferredModel != "" {
		if capabilities, ok := printerCapabilitiesMap[inferredModel]; ok {
			return capabilities
		}
	}

	// 4. Default fallback for unknown models
	return defaultPrinterCapability
}

// ensureCapabilitiesLoaded lazily unmarshals the embedded JSON data into the global map.
// This operation is thread-safe and performed only once.
func ensureCapabilitiesLoaded() {
	capabilitiesOnce.Do(func() {
		printerCapabilitiesMap = make(map[string]PrinterCapability)
		aliasCapabilitiesMap = make(map[string]PrinterCapability)

		if err := json.Unmarshal(printerCapabilitiesJSON, &printerCapabilitiesMap); err != nil {
			slog.Error("Failed to unmarshal printer capabilities", "error", err)
			return
		}

		// Populate alias map
		for code, cap := range printerCapabilitiesMap {
			aliasCapabilitiesMap[normalizeModelKey(code)] = cap
			aliasCapabilitiesMap[normalizeModelKey(cap.DisplayName)] = cap
		}

		// Aliases not naturally matched by DisplayName normalization
		if blp001, ok := printerCapabilitiesMap["BL-P001"]; ok {
			aliasCapabilitiesMap["x1c"] = blp001
		}
	})
}
