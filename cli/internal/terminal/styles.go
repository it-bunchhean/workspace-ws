// Package terminal holds everything about how ws talks to the screen:
// colors, labels and the [ws] message helpers.
package terminal

import (
	"fmt"
	"os"
	"runtime"
)

const reset = "\x1b[0m"

// service labels cycle through these colors
var palette = []string{"36", "32", "33", "35", "34", "96", "92", "93"}

// enabled reports whether f is a terminal that should get colors.
func enabled(f *os.File) bool {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	info, err := f.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	if runtime.GOOS == "windows" {
		// only terminals known to understand ANSI codes
		return os.Getenv("WT_SESSION") != "" || os.Getenv("TERM") != ""
	}
	return true
}

func paint(f *os.File, code, s string) string {
	if !enabled(f) {
		return s
	}
	return "\x1b[" + code + "m" + s + reset
}

// Label returns "[name]" in a color picked by index, for prefixing service output.
func Label(name string, index int) string {
	return paint(os.Stdout, palette[index%len(palette)], "["+name+"]")
}

// Green and Dim color a fragment of text for stdout (used in tables).
func Green(s string) string { return paint(os.Stdout, "32", s) }
func Dim(s string) string   { return paint(os.Stdout, "2", s) }

func prefix(f *os.File, code string) string { return paint(f, code, "[ws]") }

// Infof prints a normal [ws] message.
func Infof(format string, a ...any) {
	fmt.Fprintln(os.Stdout, prefix(os.Stdout, "1;36"), fmt.Sprintf(format, a...))
}

// Successf prints a [ws] message in green.
func Successf(format string, a ...any) {
	fmt.Fprintln(os.Stdout, prefix(os.Stdout, "1;32"), fmt.Sprintf(format, a...))
}

// Warnf prints a warning to stderr.
func Warnf(format string, a ...any) {
	fmt.Fprintln(os.Stderr, prefix(os.Stderr, "1;33"), fmt.Sprintf(format, a...))
}

// Errorf prints an error to stderr.
func Errorf(format string, a ...any) {
	fmt.Fprintln(os.Stderr, prefix(os.Stderr, "1;31"), fmt.Sprintf(format, a...))
}
