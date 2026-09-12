package ux

import (
	"testing"
	"time"
)

// TestEnabled_NoColorEnv tests that Enabled() returns false when NO_COLOR is set.
func TestEnabled_NoColorEnv(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	t.Setenv("TERM", "xterm")

	if Enabled() {
		t.Error("Enabled() = true with NO_COLOR set")
	}
}

// TestEnabled_TermDumb tests that Enabled() returns false when TERM=dumb.
func TestEnabled_TermDumb(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "dumb")

	if Enabled() {
		t.Error("Enabled() = true with TERM=dumb")
	}
}

// TestSetNoColorOverride tests that SetNoColor forces Enabled() false even
// when the environment would allow color, and that SetNoColor(false) clears
// the override.
func TestSetNoColorOverride(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm")
	t.Cleanup(func() { SetNoColor(false) })

	SetNoColor(true)
	if Enabled() {
		t.Error("Enabled() = true while the no-color override is on")
	}
	if !noColorOverride {
		t.Error("SetNoColor(true) did not set the override")
	}

	SetNoColor(false)
	if noColorOverride {
		t.Error("SetNoColor(false) did not clear the override")
	}
}

// TestDurationEdgeCases tests Duration formatting at boundary values.
func TestDurationEdgeCases(t *testing.T) {
	cases := []struct {
		input    time.Duration
		expected string
	}{
		{0, "<1ms"},
		{time.Millisecond - 1, "<1ms"},
		{time.Millisecond, "1.0ms"},
		{10 * time.Millisecond, "10.0ms"},
		{time.Second, "1.0s"},
		{1500 * time.Millisecond, "1.5s"},
		{10 * time.Second, "10.0s"},
		{time.Hour, "3600.0s"},
	}

	for _, tc := range cases {
		if got := Duration(tc.input); got != tc.expected {
			t.Errorf("Duration(%v) = %q, want %q", tc.input, got, tc.expected)
		}
	}
}

// TestHumanBytesEdgeCases tests HumanBytes formatting at boundary values.
func TestHumanBytesEdgeCases(t *testing.T) {
	cases := []struct {
		input    int64
		expected string
	}{
		{0, "0 B"},
		{1, "1 B"},
		{999, "999 B"},
		{1023, "1023 B"},
		{1024, "1.0 KB"},
		{1024*1024 - 1, "1024.0 KB"}, // just under 1MB
		{1024 * 1024, "1.0 MB"},
		{1.5 * 1024 * 1024, "1.5 MB"},
		{100 * 1024 * 1024, "100.0 MB"},
	}

	for _, tc := range cases {
		if got := HumanBytes(tc.input); got != tc.expected {
			t.Errorf("HumanBytes(%d) = %q, want %q", tc.input, got, tc.expected)
		}
	}
}

// TestCountEdgeCases tests Count formatting at boundary values.
func TestCountEdgeCases(t *testing.T) {
	cases := []struct {
		input    int
		expected string
	}{
		{0, "0"},
		{1, "1"},
		{999, "999"},
		{1000, "1,000"},
		{1023, "1,023"},
		{1024, "1,024"},
		{10000, "10,000"},
		{100000, "100,000"},
		{1000000, "1,000,000"},
	}

	for _, tc := range cases {
		if got := Count(tc.input); got != tc.expected {
			t.Errorf("Count(%d) = %q, want %q", tc.input, got, tc.expected)
		}
	}
}
