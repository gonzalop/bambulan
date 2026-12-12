# Release Notes v0.10.1

This release fixes serial-based printer model detection (including the Bambu Lab P2S bed temperature limit bug in #15), adds Bambu Lab P3C capabilities, modernizes the web dashboard with native HTML/CSS primitives, hardens Home Assistant MQTT templates, and updates the Go library to `encoding/json/v2` with idiomatic Go API naming.

## 🖨️ Printer Detection & Capabilities
* **Newer Printer Serial Prefixes**: Added `InferModelFromSerial` mappings for P2S (`22E` → `N7`, fixes #15), P3C (`331` → `N11`), A2L (`26A` → `N9`), X2D (`20P` → `N6`), H2S (`093` → `O1S`), H2D (`094` → `O1D`), H2D Pro (`239` → `O1E`), H2C (`31B` → `O1C`), and H3C (`32X` → `N10`).
* **Corrected Existing Prefixes**: Fixed swapped P1S/P1P prefixes (`01P` → `C12`, `01S` → `C11`) and X1E/A1 prefixes (`03W` → `C13`, `039` → `N2S`) to match the official Bambu Lab serial scheme.
* **Startup Model Detection**: `NewMQTTClient` now initializes `DeviceModel` and nozzle/bed temperature limits from the serial prefix immediately, so early telemetry cannot overwrite the model before `get_version` arrives. Automatic promotion to `C12` (P1S) is now restricted to `C11` instead of empty/unknown models.
* **Bambu Lab P3C (`N11`)**: Added capability definitions to `printer_capabilities.json`, and updated `gen-capabilities` to emit deterministic, newline-terminated JSON.

## 🖥️ Web Dashboard
* **Native HTML/CSS UI**: Replaced custom modal overlays with native `<dialog>` elements (with `::backdrop` scroll containment and light-dismiss), file manager dropdowns with native `popover="auto"` menus and CSS Anchor Positioning, and progress bars with native `<progress>` elements.
* **Color Scheme**: Follows OS light/dark preferences via `<meta name="color-scheme">` and `light-dark()` tokens, syncing manual theme overrides across tabs.
* **Accessibility & Safety**: Added landmarks, focus-visible rings, labels, and reduced-motion support; extracted shared theme/dialog helpers into `/common.js`; and replaced remaining `innerHTML` sinks with DOM APIs.

## 🏠 Home Assistant
* **Safe Value Templates**: Discovery templates for sensors, selects, and numbers now use `value_json.get(...)`, avoiding Home Assistant warnings when optional keys are omitted.
* **Print File & AMS Remain**: Publishes `print_file` state matching the active SD card file, and always discovers AMS slot remain sensors when supported so retained configs stay fresh on startup.
* **Dashboard Template**: Updated `homeassistant/dashboard.yaml` to use model-specific max nozzle and bed temperatures.

## 🔧 Go Library & CLI
* **`encoding/json/v2`**: Migrated JSON marshaling and unmarshaling across all packages from `encoding/json` to `encoding/json/v2`.
* **Go API Refinements**: Aligned exported names and signatures with Go conventions — `CapabilitiesForModel` (replaces `GetPrinterCapabilities`), `PrinterStatus` (replaces `GetPrinterStatus`), `PrintStageName` (replaces `GetPrintStageName`), `RTSPURL` (replaces `GetRTSPURL`), added `context.Context` to `CameraClient.StartStream` and `CaptureFrame`, and exported `ErrNotConnected`.
* **Version Output**: `bambulan --version` now prints `<version> (built <date>)`.

## 📦 Dependencies & Build
* **Dependency Updates**:
  * Bumped `github.com/alecthomas/kong` to `v1.17.0`.
  * Bumped `github.com/gonzalop/mq` to `v0.13.0`.
* **Tooling**: Standardized `Makefile` targets and enabled `revive` linting across all packages.
