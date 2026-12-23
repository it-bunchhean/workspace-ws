package terminal

import (
	"fmt"
	"os"
	"runtime"
	"strings"

	"charm.land/lipgloss/v2"
)

var (
	accentColor   = lipgloss.Color("6")
	dimColor      = lipgloss.Color("8")
	greenColor    = lipgloss.Color("2")
	redColor      = lipgloss.Color("1")
	yellowColor   = lipgloss.Color("3")
	whiteColor    = lipgloss.Color("15")
	blackColor    = lipgloss.Color("0")
	previewColor  = lipgloss.Color("7")
	questionColor = lipgloss.Color("5")

	accentStyle = lipgloss.NewStyle().
			Foreground(accentColor)

	dimStyle = lipgloss.NewStyle().
			Foreground(dimColor)

	greenStyle = lipgloss.NewStyle().
			Foreground(greenColor)

	redStyle = lipgloss.NewStyle().
			Foreground(redColor)

	yellowStyle = lipgloss.NewStyle().
			Foreground(yellowColor)

	boldStyle = lipgloss.NewStyle().
			Bold(true)

	previewStyle = lipgloss.NewStyle().
			Foreground(previewColor)

	brandStyle   = boldStyle.Foreground(accentColor)
	stepStyle    = boldStyle.Foreground(accentColor)
	headerStyle  = boldStyle
	sectionStyle = accentStyle
	ruleStyle    = dimStyle
	badgeStyle   = lipgloss.NewStyle().Foreground(blackColor).Background(accentColor)

	successBadgeStyle  = lipgloss.NewStyle().Foreground(blackColor).Background(greenColor)
	errorBadgeStyle    = lipgloss.NewStyle().Foreground(whiteColor).Background(redColor)
	questionBadgeStyle = lipgloss.NewStyle().Foreground(whiteColor).Background(questionColor)
	warningBadgeStyle  = lipgloss.NewStyle().Foreground(blackColor).Background(yellowColor)
)

func colorEnabled(f *os.File) bool {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}

	info, err := f.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}

	if runtime.GOOS == "windows" {
		return os.Getenv("WT_SESSION") != "" || os.Getenv("TERM") != ""
	}

	return true
}

func style(f *os.File, s lipgloss.Style, text string) string {
	if !colorEnabled(f) {
		return text
	}

	return s.Render(text)
}

// Basic styles

func Accent(s string) string {
	return style(os.Stdout, accentStyle, s)
}

func Green(s string) string {
	return style(os.Stdout, greenStyle, s)
}

func Dim(s string) string {
	return style(os.Stdout, dimStyle, s)
}

func Error(s string) string {
	return style(os.Stderr, redStyle, s)
}

func Bold(s string) string {
	return style(os.Stdout, boldStyle, s)
}

// Branding and layout

func Header(title, description string) {
	fmt.Fprintln(os.Stdout)
	fmt.Fprintf(os.Stdout, "%s  %s\n",
		style(os.Stdout, brandStyle, "ws"),
		style(os.Stdout, headerStyle, title),
	)

	if description != "" {
		fmt.Fprintf(os.Stdout, "  %s\n", Dim(description))
	}

	fmt.Fprintln(os.Stdout)
}

func Section(title string) {
	fmt.Fprintf(os.Stdout, "  %s\n", style(os.Stdout, sectionStyle, title))
}

func Step(current, total int, title string) {
	progress := style(os.Stdout, stepStyle, fmt.Sprintf("%d/%d", current, total))

	fmt.Fprintf(os.Stdout, "\n  %s  %s\n", progress, Bold(title))
}

func Rule() {
	fmt.Fprintln(os.Stdout, style(os.Stdout, ruleStyle, "  ────────────────────────"))
}

// YAML preview

func PreviewYAML(data string) {
	fmt.Fprintln(os.Stdout)

	fmt.Fprintf(os.Stdout, "  %s\n", Accent("workspace.yaml"))

	if !colorEnabled(os.Stdout) {
		fmt.Println(indent(data, "  "))
		return
	}

	fmt.Println(previewStyle.Render(indent(strings.TrimSpace(data), "  ")))
}

func indent(text, prefix string) string {
	lines := strings.Split(text, "\n")

	for i := range lines {
		lines[i] = prefix + lines[i]
	}

	return strings.Join(lines, "\n")
}

// Labels and badges

func Label(name string, _ int) string {
	return style(os.Stdout, accentStyle, "["+name+"]")
}

func Badge(label, kind string) string {
	s := badgeStyle

	switch kind {
	case "start", "done", "success":
		s = successBadgeStyle

	case "danger", "error":
		s = errorBadgeStyle

	case "question":
		s = questionBadgeStyle

	case "warning":
		s = warningBadgeStyle
	}

	if !colorEnabled(os.Stdout) {
		return "[" + label + "]"
	}

	return s.Bold(true).Render(" " + label + " ")
}

// Status messages

func Infof(format string, a ...any) {
	statusf(os.Stdout, "→", accentStyle, format, a...)
}

func Successf(format string, a ...any) {
	statusf(os.Stdout, "✓", greenStyle, format, a...)
}

func Warnf(format string, a ...any) {
	statusf(os.Stderr, "!", yellowStyle, format, a...)
}

func Errorf(format string, a ...any) {
	statusf(os.Stderr, "✗", redStyle, format, a...)
}

func statusf(out *os.File, marker string, markerStyle lipgloss.Style, format string, a ...any) {
	fmt.Fprintf(out, "%s %s\n", style(out, markerStyle.Bold(true), marker), fmt.Sprintf(format, a...))
}

func Dimf(format string, a ...any) {
	fmt.Fprintln(os.Stdout, Dim(fmt.Sprintf(format, a...)))
}

func Hintf(format string, a ...any) {
	fmt.Fprintf(os.Stdout, "  %s\n", fmt.Sprintf(format, a...))
}

// Question and information lines
func Question(label, message, hint string, width int) {
	QuestionKind(label, "question", message, hint, width)
}

func QuestionKind(label, kind, message, hint string, width int) {
	fmt.Fprintln(os.Stdout)

	pad := width - lipgloss.Width(label)
	if pad < 0 {
		pad = 0
	}

	fmt.Fprintf(os.Stdout, "%s %s %s\n",
		strings.Repeat(" ", pad),
		Badge(label, kind),
		message,
	)

	if hint != "" {
		fmt.Fprintf(os.Stdout, "%s %s\n",
			strings.Repeat(" ", width+3),
			Dim(hint),
		)
	}
}

func Line(label, kind, message string, width int) {
	pad := width - lipgloss.Width(label)
	if pad < 0 {
		pad = 0
	}

	fmt.Fprintf(os.Stdout, "%s %s %s\n",
		strings.Repeat(" ", pad),
		Badge(label, kind),
		message,
	)
}

func ErrorLine(message string) {
	Errorf("%s", message)
}

func Cancelled() {
	statusf(os.Stdout, "!", yellowStyle, "Cancelled. No changes made.")
}
