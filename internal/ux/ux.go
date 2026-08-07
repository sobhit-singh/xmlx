// Package ux provides shared output styling and formatting helpers used by
// every command so the CLI has one consistent look.
package ux

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/mattn/go-isatty"
	"github.com/muesli/termenv"
)

// Enabled reports whether ANSI colors should be emitted on stdout.
func Enabled() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if os.Getenv("TERM") == "dumb" {
		return false
	}
	return isatty.IsTerminal(os.Stdout.Fd())
}

var profile = termenv.ColorProfile()

func color(code string, s string) string {
	if !Enabled() {
		return s
	}
	return termenv.String(s).Foreground(profile.Color(code)).String()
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

// Blue renders s in blue.
func Blue(s string) string { return color("4", s) }

// Magenta renders s in magenta.
func Magenta(s string) string { return color("5", s) }

// Bold wraps s in ANSI bold when colors are enabled.
func Bold(s string) string {
	if !Enabled() {
		return s
	}
	return termenv.String(s).Bold().String()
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

// Bar renders a horizontal progress bar of width w filled to pct (0-1).
func Bar(pct float64, w int) string {
	if w < 1 {
		return ""
	}
	filled := int(pct * float64(w))
	if filled > w {
		filled = w
	}
	if !Enabled() {
		return strings.Repeat("#", filled) + strings.Repeat("-", w-filled)
	}
	f := termenv.String(strings.Repeat("█", filled))
	rest := termenv.String(strings.Repeat("░", w-filled))
	if pct >= 1 {
		f = f.Foreground(profile.Color("2"))
	} else {
		f = f.Foreground(profile.Color("6"))
	}
	return f.String() + rest.Faint().String()
}
