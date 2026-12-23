package terminal

import (
	"fmt"
	"os"
	"runtime"
	"strings"

	"charm.land/lipgloss/v2"
)

var (
	accentStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("6"))

	dimStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("8"))

	greenStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("2"))

	redStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("1"))

	yellowStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("3"))

	boldStyle = lipgloss.NewStyle().
			Bold(true)

	previewStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("7"))

	palette = []string{"6", "2", "3", "5", "4", "14", "10", "11"}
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
		style(os.Stdout, boldStyle.Foreground(lipgloss.Color("6")), "ws"),
		Bold(title),
	)

	if description != "" {
		fmt.Fprintf(os.Stdout, "   %s\n", Dim(description))
	}

	fmt.Fprintln(os.Stdout)
}

func Section(title string) {
	fmt.Fprintln(os.Stdout)
	fmt.Fprintf(os.Stdout, "  %s\n", Accent(title))
}

func Step(current, total int, title string) {
	progress := lipgloss.NewStyle().
		Foreground(lipgloss.Color("6")).
		Bold(true).
		Render(fmt.Sprintf("%d/%d", current, total))

	fmt.Fprintf(os.Stdout, "\n  %s  %s\n", progress, Bold(title))
}

func Rule() {
	fmt.Fprintln(os.Stdout, Dim("  ─────────────────────────────────────"))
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

func Label(name string, index int) string {
	s := lipgloss.NewStyle().
		Foreground(lipgloss.Color(palette[index%len(palette)]))

	return style(os.Stdout, s, "["+name+"]")
}

func Badge(label, kind string) string {
	s := lipgloss.NewStyle().
		Foreground(lipgloss.Color("0")).
		Background(lipgloss.Color("6"))

	switch kind {
	case "start", "done", "success":
		s = lipgloss.NewStyle().
			Foreground(lipgloss.Color("0")).
			Background(lipgloss.Color("2"))

	case "danger", "error":
		s = lipgloss.NewStyle().
			Foreground(lipgloss.Color("15")).
			Background(lipgloss.Color("1"))

	case "question":
		s = lipgloss.NewStyle().
			Foreground(lipgloss.Color("15")).
			Background(lipgloss.Color("5"))

	case "warning":
		s = lipgloss.NewStyle().
			Foreground(lipgloss.Color("0")).
			Background(lipgloss.Color("3"))
	}

	if !colorEnabled(os.Stdout) {
		return "[" + label + "]"
	}

	return s.Bold(true).Render(" " + label + " ")
}

// Status messages

func Infof(format string, a ...any) {
	fmt.Fprintf(os.Stdout, "%s %s\n",
		style(os.Stdout, boldStyle.Foreground(lipgloss.Color("6")), "ws"),
		fmt.Sprintf(format, a...),
	)
}

func Successf(format string, a ...any) {
	fmt.Fprintf(os.Stdout, "%s %s\n",
		style(os.Stdout, greenStyle, "✔"),
		fmt.Sprintf(format, a...),
	)
}

func Warnf(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "%s %s\n",
		style(os.Stderr, yellowStyle, "!"),
		fmt.Sprintf(format, a...),
	)
}

func Errorf(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "%s %s\n",
		style(os.Stderr, redStyle, "✖"),
		fmt.Sprintf(format, a...),
	)
}

func Dimf(format string, a ...any) {
	fmt.Fprintln(os.Stdout, Dim(fmt.Sprintf(format, a...)))
}

func Hintf(format string, a ...any) {
	fmt.Fprintf(os.Stdout, "  %s %s\n",
		Dim("›"),
		fmt.Sprintf(format, a...),
	)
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
	fmt.Fprintln(os.Stderr, Badge("error", "error"), message)
}
