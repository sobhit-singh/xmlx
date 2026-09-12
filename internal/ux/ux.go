// Package ux provides shared output styling and formatting helpers used by
// every command so the CLI has one consistent look.
package ux

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/mattn/go-isatty"
)

// noColorOverride mirrors the CLI --no-color flag so every ux-styled output
// path honors it, not only paths that check the flag themselves.
var noColorOverride bool

// SetNoColor forces Enabled to report false while v is true, and restores
// normal environment/TTY detection when v is false.
func SetNoColor(v bool) {
	noColorOverride = v
}

// Enabled reports whether ANSI colors should be emitted on stdout.
func Enabled() bool {
	if noColorOverride {
		return false
	}
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if os.Getenv("TERM") == "dumb" {
		return false
	}
	return isatty.IsTerminal(os.Stdout.Fd())
}

func color(code string, s string) string {
	if !Enabled() {
		return s
	}
	return "\x1b[38;5;" + code + "m" + s + "\x1b[0m"
}

// Dim renders s in faint style.
func Dim(s string) string { return color("245", s) }

// Green renders s in green.
func Green(s string) string { return color("2", s) }

// Red renders s in red.
func Red(s string) string { return color("1", s) }

// Yellow renders s in yellow.
func Yellow(s string) string { return color("3", s) }

// Cyan renders s in cyan.
func Cyan(s string) string { return color("6", s) }

// Magenta renders s in magenta.
func Magenta(s string) string { return color("5", s) }

// Bold wraps s in ANSI bold when colors are enabled.
func Bold(s string) string {
	if !Enabled() {
		return s
	}
	return "\x1b[1m" + s + "\x1b[0m"
}

// Duration formats a duration for display: <1ms, 12.4ms, 1.2s.
func Duration(d time.Duration) string {
	switch {
	case d < time.Millisecond:
		return "<1ms"
	case d < time.Second:
		return strconv.FormatFloat(float64(d)/float64(time.Millisecond), 'f', 1, 64) + "ms"
	default:
		return strconv.FormatFloat(d.Seconds(), 'f', 1, 64) + "s"
	}
}

// HumanBytes formats a byte count: 512 B, 8.0 KB, 1.2 MB.
func HumanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return strconv.FormatInt(n, 10) + " B"
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return strconv.FormatFloat(float64(n)/float64(div), 'f', 1, 64) + " " + string("KMGTPE"[exp]) + "B"
}

// Count formats an integer with thousands separators: 1024 -> 1,024.
func Count(n int) string {
	s := strconv.Itoa(n)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	return b.String()
}
