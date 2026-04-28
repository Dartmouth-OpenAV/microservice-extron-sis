package main

import (
	"testing"
)

// TestDmpCalc tests the core mix-point address calculation.
func TestDmpCalc(t *testing.T) {
	tests := []struct {
		name    string
		table   TableKey
		row     int
		col     int
		want    string
		wantErr bool
	}{
		{"MicToOut base address", MicToOut, 0, 0, "20000", false},
		{"MicToOut row 1 col 2", MicToOut, 1, 2, "20102", false},
		{"VRetToOut base address", VRetToOut, 0, 0, "22000", false},
		{"EXPInToOut base address", EXPInToOut, 0, 0, "23600", false},
		{"MicToSend base address", MicToSend, 0, 0, "20016", false},
		{"VRetToSend base address", VRetToSend, 0, 0, "22016", false},
		{"EXPInToSend base address", EXPInToSend, 0, 0, "23616", false},
		{"MicToEXPOut base address", MicToEXPOut, 0, 0, "20032", false},
		{"VRetToEXPOut base address", VRetToEXPOut, 0, 0, "22032", false},
		{"MicToOut row 5 col 3", MicToOut, 5, 3, "20503", false},
		{"unknown table key", TableKey("BadKey"), 0, 0, "", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := dmpCalc(tc.table, tc.row, tc.col)
			if tc.wantErr {
				if err == nil {
					t.Errorf("dmpCalc(%q, %d, %d) expected error, got nil", tc.table, tc.row, tc.col)
				}
				return
			}
			if err != nil {
				t.Fatalf("dmpCalc(%q, %d, %d) unexpected error: %v", tc.table, tc.row, tc.col, err)
			}
			if got != tc.want {
				t.Errorf("dmpCalc(%q, %d, %d) = %q, want %q", tc.table, tc.row, tc.col, got, tc.want)
			}
		})
	}
}

// TestMicInputToOutputNumber tests Mic/Line → Line out (Table 3).
func TestMicInputToOutputNumber(t *testing.T) {
	tests := []struct {
		input, output string
		want          string
		wantErr       bool
	}{
		{"1", "1", "20000", false},
		{"2", "3", "20102", false},
		{"1", "2", "20001", false},
		{"abc", "1", "", true},
		{"1", "xyz", "", true},
	}

	for _, tc := range tests {
		got, err := micInputToOutputNumber(tc.input, tc.output)
		if tc.wantErr {
			if err == nil {
				t.Errorf("micInputToOutputNumber(%q, %q) expected error, got nil", tc.input, tc.output)
			}
			continue
		}
		if err != nil {
			t.Fatalf("micInputToOutputNumber(%q, %q) unexpected error: %v", tc.input, tc.output, err)
		}
		if got != tc.want {
			t.Errorf("micInputToOutputNumber(%q, %q) = %q, want %q", tc.input, tc.output, got, tc.want)
		}
	}
}

// TestVirtualReturnToOutput tests Virtual Return A-H → Line out (Table 4).
func TestVirtualReturnToOutput(t *testing.T) {
	tests := []struct {
		vret, output string
		want         string
		wantErr      bool
	}{
		{"A", "1", "22000", false},
		{"B", "2", "22101", false},
		{"H", "1", "22700", false},
		{"I", "1", "", true},  // out of range
		{"", "1", "", true},   // empty
		{"AB", "1", "", true}, // too long
		{"A", "0", "", true},  // output < 1 is invalid
		{"A", "xyz", "", true},
	}

	for _, tc := range tests {
		got, err := virtualReturnToOutput(tc.vret, tc.output)
		if tc.wantErr {
			if err == nil {
				t.Errorf("virtualReturnToOutput(%q, %q) expected error, got nil", tc.vret, tc.output)
			}
			continue
		}
		if err != nil {
			t.Fatalf("virtualReturnToOutput(%q, %q) unexpected error: %v", tc.vret, tc.output, err)
		}
		if got != tc.want {
			t.Errorf("virtualReturnToOutput(%q, %q) = %q, want %q", tc.vret, tc.output, got, tc.want)
		}
	}
}

// TestEXPInputToOutput tests EXP input → Line out (Table 5).
func TestEXPInputToOutput(t *testing.T) {
	tests := []struct {
		expIn, output string
		want          string
		wantErr       bool
	}{
		{"1", "1", "23600", false},
		{"2", "1", "23700", false},
		{"1", "2", "23601", false},
		{"abc", "1", "", true},
		{"1", "xyz", "", true},
	}

	for _, tc := range tests {
		got, err := eXPInputToOutput(tc.expIn, tc.output)
		if tc.wantErr {
			if err == nil {
				t.Errorf("eXPInputToOutput(%q, %q) expected error, got nil", tc.expIn, tc.output)
			}
			continue
		}
		if err != nil {
			t.Fatalf("eXPInputToOutput(%q, %q) unexpected error: %v", tc.expIn, tc.output, err)
		}
		if got != tc.want {
			t.Errorf("eXPInputToOutput(%q, %q) = %q, want %q", tc.expIn, tc.output, got, tc.want)
		}
	}
}

// TestMicInputToVirtualSend tests Mic/Line input → Virtual Send A-H (Table 6).
func TestMicInputToVirtualSend(t *testing.T) {
	tests := []struct {
		input, send string
		want        string
		wantErr     bool
	}{
		{"1", "A", "20016", false},
		{"2", "B", "20117", false},
		{"1", "H", "20023", false},
		{"abc", "A", "", true},
		{"1", "I", "", true},
		{"1", "", "", true},
		{"1", "AB", "", true},
	}

	for _, tc := range tests {
		got, err := micInputToVirtualSend(tc.input, tc.send)
		if tc.wantErr {
			if err == nil {
				t.Errorf("micInputToVirtualSend(%q, %q) expected error, got nil", tc.input, tc.send)
			}
			continue
		}
		if err != nil {
			t.Fatalf("micInputToVirtualSend(%q, %q) unexpected error: %v", tc.input, tc.send, err)
		}
		if got != tc.want {
			t.Errorf("micInputToVirtualSend(%q, %q) = %q, want %q", tc.input, tc.send, got, tc.want)
		}
	}
}

// TestVirtualReturnToVirtualSend tests Virtual Return A-H → Virtual Send A-H (Table 7).
func TestVirtualReturnToVirtualSend(t *testing.T) {
	tests := []struct {
		vret, send string
		want       string
		wantErr    bool
	}{
		{"A", "A", "22016", false},
		{"B", "C", "22118", false},
		{"H", "H", "22723", false},
		{"I", "A", "", true},
		{"A", "I", "", true},
		{"", "A", "", true},
		{"A", "", "", true},
	}

	for _, tc := range tests {
		got, err := virtualReturnToVirtualSend(tc.vret, tc.send)
		if tc.wantErr {
			if err == nil {
				t.Errorf("virtualReturnToVirtualSend(%q, %q) expected error, got nil", tc.vret, tc.send)
			}
			continue
		}
		if err != nil {
			t.Fatalf("virtualReturnToVirtualSend(%q, %q) unexpected error: %v", tc.vret, tc.send, err)
		}
		if got != tc.want {
			t.Errorf("virtualReturnToVirtualSend(%q, %q) = %q, want %q", tc.vret, tc.send, got, tc.want)
		}
	}
}

// TestEXPInputToVirtualSend tests EXP input → Virtual Send A-H (Table 8).
func TestEXPInputToVirtualSend(t *testing.T) {
	tests := []struct {
		expIn, send string
		want        string
		wantErr     bool
	}{
		{"1", "A", "23616", false},
		{"2", "B", "23717", false},
		{"abc", "A", "", true},
		{"1", "I", "", true},
	}

	for _, tc := range tests {
		got, err := eXPInputToVirtualSend(tc.expIn, tc.send)
		if tc.wantErr {
			if err == nil {
				t.Errorf("eXPInputToVirtualSend(%q, %q) expected error, got nil", tc.expIn, tc.send)
			}
			continue
		}
		if err != nil {
			t.Fatalf("eXPInputToVirtualSend(%q, %q) unexpected error: %v", tc.expIn, tc.send, err)
		}
		if got != tc.want {
			t.Errorf("eXPInputToVirtualSend(%q, %q) = %q, want %q", tc.expIn, tc.send, got, tc.want)
		}
	}
}

// TestMicInputToEXPOutput tests Mic/Line input → EXP out (Table 9).
func TestMicInputToEXPOutput(t *testing.T) {
	tests := []struct {
		input, expOut string
		want          string
		wantErr       bool
	}{
		{"1", "1", "20032", false},
		{"2", "2", "20133", false},
		{"abc", "1", "", true},
		{"1", "xyz", "", true},
	}

	for _, tc := range tests {
		got, err := micInputToEXPOutput(tc.input, tc.expOut)
		if tc.wantErr {
			if err == nil {
				t.Errorf("micInputToEXPOutput(%q, %q) expected error, got nil", tc.input, tc.expOut)
			}
			continue
		}
		if err != nil {
			t.Fatalf("micInputToEXPOutput(%q, %q) unexpected error: %v", tc.input, tc.expOut, err)
		}
		if got != tc.want {
			t.Errorf("micInputToEXPOutput(%q, %q) = %q, want %q", tc.input, tc.expOut, got, tc.want)
		}
	}
}

// TestVirtualReturnToEXPOutput tests Virtual Return A-H → EXP out (Table 10).
func TestVirtualReturnToEXPOutput(t *testing.T) {
	tests := []struct {
		vret, expOut string
		want         string
		wantErr      bool
	}{
		{"A", "1", "22032", false},
		{"B", "2", "22133", false},
		{"I", "1", "", true},
		{"A", "xyz", "", true},
	}

	for _, tc := range tests {
		got, err := virtualReturnToEXPOutput(tc.vret, tc.expOut)
		if tc.wantErr {
			if err == nil {
				t.Errorf("virtualReturnToEXPOutput(%q, %q) expected error, got nil", tc.vret, tc.expOut)
			}
			continue
		}
		if err != nil {
			t.Fatalf("virtualReturnToEXPOutput(%q, %q) unexpected error: %v", tc.vret, tc.expOut, err)
		}
		if got != tc.want {
			t.Errorf("virtualReturnToEXPOutput(%q, %q) = %q, want %q", tc.vret, tc.expOut, got, tc.want)
		}
	}
}

// TestCalculateDmpMixPointNumber tests the top-level routing function.
func TestCalculateDmpMixPointNumber(t *testing.T) {
	tests := []struct {
		input, output string
		want          string
		wantErr       bool
	}{
		{"MicToOut1", "1", "20000", false},
		{"MicToOut2", "3", "20102", false},
		{"VRetToOutA", "1", "22000", false},
		{"EXPInToOut1", "1", "23600", false},
		{"MicToSend1", "A", "20016", false},
		{"VRetToSendA", "A", "22016", false},
		{"EXPInToSend1", "A", "23616", false},
		{"MicToEXPOut1", "1", "20032", false},
		{"VRetToEXPOutA", "1", "22032", false},
		{"UnknownPrefix1", "1", "", true},
	}

	for _, tc := range tests {
		got, err := calculateDmpMixPointNumber(tc.input, tc.output)
		if tc.wantErr {
			if err == nil {
				t.Errorf("calculateDmpMixPointNumber(%q, %q) expected error, got nil", tc.input, tc.output)
			}
			continue
		}
		if err != nil {
			t.Fatalf("calculateDmpMixPointNumber(%q, %q) unexpected error: %v", tc.input, tc.output, err)
		}
		if got != tc.want {
			t.Errorf("calculateDmpMixPointNumber(%q, %q) = %q, want %q", tc.input, tc.output, got, tc.want)
		}
	}
}
