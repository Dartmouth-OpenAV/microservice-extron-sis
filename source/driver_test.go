package main

import (
	"testing"
)

// TestIsEven tests the isEven helper.
func TestIsEven(t *testing.T) {
	tests := []struct {
		n    int
		want bool
	}{
		{0, true},
		{1, false},
		{2, true},
		{3, false},
		{100, true},
		{-2, true},
		{-3, false},
	}

	for _, tc := range tests {
		got := isEven(tc.n)
		if got != tc.want {
			t.Errorf("isEven(%d) = %v, want %v", tc.n, got, tc.want)
		}
	}
}

// TestStringIntToStringBool tests the int-string to bool-string converter.
func TestStringIntToStringBool(t *testing.T) {
	tests := []struct {
		input   string
		want    string
		wantErr bool
	}{
		{"1", `"true"`, false},
		{"0", `"false"`, false},
		{"2", "", true},
		{"", "", true},
		{"true", "", true},
		{"-1", "", true},
	}

	for _, tc := range tests {
		got, err := stringIntToStringBool("testSocket", tc.input)
		if tc.wantErr {
			if err == nil {
				t.Errorf("stringIntToStringBool(%q) expected error, got nil", tc.input)
			}
			continue
		}
		if err != nil {
			t.Fatalf("stringIntToStringBool(%q) unexpected error: %v", tc.input, err)
		}
		if got != tc.want {
			t.Errorf("stringIntToStringBool(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

// TestNewTransformVolume tests percent → tenths-of-dB conversion.
func TestNewTransformVolume(t *testing.T) {
	tests := []struct {
		input   string
		want    string
		wantErr bool
	}{
		{"0", "-1000", false},
		{"100", "120", false},
		{"-5", "-1000", false}, // clamped to 0%
		{"105", "120", false},  // clamped to 100%
		{"abc", "", true},
		{`"50"`, "-170", false}, // quoted input (as framework sends it)
	}

	for _, tc := range tests {
		got, err := newTransformVolume(tc.input)
		if tc.wantErr {
			if err == nil {
				t.Errorf("newTransformVolume(%q) expected error, got nil", tc.input)
			}
			continue
		}
		if err != nil {
			t.Fatalf("newTransformVolume(%q) unexpected error: %v", tc.input, err)
		}
		if got != tc.want {
			t.Errorf("newTransformVolume(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

// TestNewUnTransformVolume tests tenths-of-dB → percent conversion.
func TestNewUnTransformVolume(t *testing.T) {
	tests := []struct {
		input   string
		want    string
		wantErr bool
	}{
		{"-1000", "0", false},
		{"120", "100", false},
		{"-2000", "0", false}, // clamped to -100 dB
		{"200", "100", false}, // clamped to +12 dB
		{"abc", "", true},
		{`"-1000"`, "0", false}, // quoted input (as framework sends it)
	}

	for _, tc := range tests {
		got, err := newUnTransformVolume(tc.input)
		if tc.wantErr {
			if err == nil {
				t.Errorf("newUnTransformVolume(%q) expected error, got nil", tc.input)
			}
			continue
		}
		if err != nil {
			t.Fatalf("newUnTransformVolume(%q) unexpected error: %v", tc.input, err)
		}
		if got != tc.want {
			t.Errorf("newUnTransformVolume(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

// TestTransformVolumeRoundtrip verifies that converting percent → device value → percent
// is stable at key points.
func TestTransformVolumeRoundtrip(t *testing.T) {
	percents := []string{"0", "25", "50", "76", "100"}

	for _, p := range percents {
		deviceVal, err := newTransformVolume(p)
		if err != nil {
			t.Fatalf("newTransformVolume(%q) unexpected error: %v", p, err)
		}
		got, err := newUnTransformVolume(deviceVal)
		if err != nil {
			t.Fatalf("newUnTransformVolume(%q) unexpected error: %v", deviceVal, err)
		}
		if got != p {
			t.Errorf("roundtrip(%q): transform=%q, untransform=%q, want %q", p, deviceVal, got, p)
		}
	}
}

// TestCategorizeDeviceType tests that model description strings map to the correct device type.
func TestCategorizeDeviceType(t *testing.T) {
	tests := []struct {
		description string
		want        DeviceType
	}{
		{"DMP 128 Plus C V AT", deviceTypeAudioProcessor},
		{"Digital Audio Processor", deviceTypeAudioProcessor},
		{"Presentation System ShareLink Pro", deviceTypeCollaborationSystems},
		// categorizeDeviceType receives the device's 2I model-description response, not the model name.
		// Responses that contain "matrix" (without "audio") or "xtp" map to MatrixSwitcher.
		{"Video Matrix Switcher", deviceTypeMatrixSwitcher},
		{"XTP CrossPoint 1600", deviceTypeMatrixSwitcher},
		{"Scaling Presentation Switcher IN 1608", deviceTypeScaler},
		{"Seamless Presentation Switcher IN 1804", deviceTypeScaler},
		{"Seamless Scaling Switcher IN 1808", deviceTypeScaler},
		{"Streaming Media Processor", deviceTypeStreamingMedia},
		{"Collaboration Switcher", deviceTypeCollaborationSwitcher},
		{"SW4 HD 4K Plus Switcher", deviceTypeSwitcher},
		{"Distribution Amplifier DA6 HD 4K Plus", deviceTypeDistributionAmplifier},
		{"110V AC Power Controller", deviceTypePowerController},
		{"Some Unknown Device 9000", deviceTypeUnknown},
	}

	for _, tc := range tests {
		// Use a unique socket key per test so caching doesn't interfere
		socketKey := "test_" + tc.description
		got := categorizeDeviceType(socketKey, tc.description)
		if got != tc.want {
			t.Errorf("categorizeDeviceType(%q) = %q, want %q", tc.description, got, tc.want)
		}
		// Clean up cache entry so tests remain independent
		delete(deviceTypes, socketKey)
	}
}

// TestFormatCommand tests the command string formatter.
func TestFormatCommand(t *testing.T) {
	tests := []struct {
		cmd, arg1, arg2, arg3 string
		want                  string
	}{
		{"Q\r", "", "", "", "Q\r"},
		{"%s%%\r", "3", "", "", "3%\r"},
		{"%s*%s%%\r", "2", "4", "", "2*4%\r"},
		{"%s*%s*%sAU\r", "1", "2", "3", "1*2*3AU\r"},
	}

	for _, tc := range tests {
		got := formatCommand(tc.cmd, tc.arg1, tc.arg2, tc.arg3)
		if got != tc.want {
			t.Errorf("formatCommand(%q, %q, %q, %q) = %q, want %q",
				tc.cmd, tc.arg1, tc.arg2, tc.arg3, got, tc.want)
		}
	}
}

// TestFormatDeviceErrMessage tests known and unknown error code formatting.
func TestFormatDeviceErrMessage(t *testing.T) {
	tests := []struct {
		resp        string
		wantEmpty   bool // true = expect empty string (no error)
		wantContain string
	}{
		{"E01", false, "error"},
		{"E10", false, "error"},
		{"E99", false, "error"}, // unknown Exx code
		{"OK", true, ""},
		{"In2 Vid", true, ""},
	}

	for _, tc := range tests {
		got := formatDeviceErrMessage("testSocket", tc.resp)
		if tc.wantEmpty {
			if got != "" {
				t.Errorf("formatDeviceErrMessage(%q) = %q, want empty string", tc.resp, got)
			}
		} else {
			if got == "" {
				t.Errorf("formatDeviceErrMessage(%q) = empty, want non-empty containing %q", tc.resp, tc.wantContain)
			}
		}
	}
}
