package bambulan

import (
	"fmt"
	"testing"
)

func TestCapabilities(t *testing.T) {
	// Test X1C
	x1c := CapabilitiesForModel("BL-P001")
	if x1c.DisplayName != "Bambu Lab X1 Carbon" {
		t.Errorf("Expected X1 Carbon, got %s", x1c.DisplayName)
	}
	if !x1c.HasChamberFan {
		t.Error("X1C should have chamber fan")
	}
	if x1c.MaxNozzleTemp != 300 {
		t.Errorf("expected max nozzle temp 300, got %d", x1c.MaxNozzleTemp)
	}

	if !x1c.HasAMSCapacityReporting {
		t.Error("expected X1C to support AMS capacity reporting")
	}

	// Test A2L
	a2l := CapabilitiesForModel("N9")
	if a2l.DisplayName != "Bambu Lab A2L" {
		t.Errorf("Expected A2L, got %s", a2l.DisplayName)
	}
	if a2l.MaxNozzleTemp != 300 {
		t.Errorf("expected max nozzle temp 300, got %d", a2l.MaxNozzleTemp)
	}

	// Test Aliases
	p1s := CapabilitiesForModel("P1S")
	if p1s.DisplayName != "Bambu Lab P1S" || !p1s.HasAuxFan || !p1s.HasChamberFan {
		t.Errorf("Expected P1S with fans, got %+v", p1s)
	}

	p1sLower := CapabilitiesForModel("p1s")
	if p1sLower.DisplayName != "Bambu Lab P1S" {
		t.Errorf("Expected P1S via lowercase alias, got %s", p1sLower.DisplayName)
	}

	// Test Serial Lookup
	p1sSerial := CapabilitiesForModel("01P00A12345678")
	if p1sSerial.DisplayName != "Bambu Lab P1S" {
		t.Errorf("Expected P1S via 01P serial prefix, got %s", p1sSerial.DisplayName)
	}

	p1sComboSerial := CapabilitiesForModel("01C00A12345678")
	if p1sComboSerial.DisplayName != "Bambu Lab P1S" {
		t.Errorf("Expected P1S via 01C serial prefix, got %s", p1sComboSerial.DisplayName)
	}

	p2sSerial := CapabilitiesForModel("22E00A12345678")
	if p2sSerial.DisplayName != "Bambu Lab P2S" || p2sSerial.MaxBedTemp != 110 {
		t.Errorf("Expected P2S with 110C bed limit via 22E serial prefix, got %+v", p2sSerial)
	}

	// Test Fallback
	fallback := CapabilitiesForModel("Printer")
	if !fallback.HasAuxFan || !fallback.HasChamberFan {
		t.Errorf("Expected default fallback with fans enabled, got %+v", fallback)
	}

	fmt.Println("Capabilities test passed")
}

func TestInferModelFromSerial(t *testing.T) {
	tests := []struct {
		serial      string
		wantModel   string
		wantDisplay string
	}{
		{"00M00A12345678", "BL-P001", "Bambu Lab X1 Carbon"},
		{"00W00A12345678", "BL-P001", "Bambu Lab X1 Carbon"},
		{"00100A12345678", "BL-P002", "Bambu Lab X1"},
		{"03W00A12345678", "C13", "Bambu Lab X1E"},
		{"01P00A12345678", "C12", "Bambu Lab P1S"},
		{"01C00A12345678", "C12", "Bambu Lab P1S"},
		{"01S00A12345678", "C11", "Bambu Lab P1P"},
		{"22E00A12345678", "N7", "Bambu Lab P2S"},
		{"22e00a12345678", "N7", "Bambu Lab P2S"},
		{"33100A12345678", "N11", "Bambu Lab P3C"},
		{"03000A12345678", "N1", "Bambu Lab A1 mini"},
		{"03N00A12345678", "N1", "Bambu Lab A1 mini"},
		{"03900A12345678", "N2S", "Bambu Lab A1"},
		{"01N00A12345678", "N2S", "Bambu Lab A1"},
		{"26A00A12345678", "N9", "Bambu Lab A2L"},
		{"20P00A12345678", "N6", "Bambu Lab X2D"},
		{"09300A12345678", "O1S", "Bambu Lab H2S"},
		{"09400A12345678", "O1D", "Bambu Lab H2D"},
		{"23900A12345678", "O1E", "Bambu Lab H2D Pro"},
		{"31B00A12345678", "O1C", "Bambu Lab H2C"},
		{"32X00A12345678", "N10", "Bambu Lab H3C"},
		{"ZZZ00A12345678", "", "Bambu Lab Printer"},
		{"22", "", "Bambu Lab Printer"},
	}

	for _, tc := range tests {
		gotModel := InferModelFromSerial(tc.serial)
		if gotModel != tc.wantModel {
			t.Errorf("InferModelFromSerial(%q) = %q, want %q", tc.serial, gotModel, tc.wantModel)
		}
		caps := CapabilitiesForModel(tc.serial)
		if caps.DisplayName != tc.wantDisplay {
			t.Errorf("CapabilitiesForModel(%q).DisplayName = %q, want %q", tc.serial, caps.DisplayName, tc.wantDisplay)
		}
	}
}
