package terminal

import (
	"os"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

func promptTheme(_ bool) *huh.Styles {
	t := huh.ThemeBase(false)

	// Remove default backgrounds and cards.
	t.Focused.Base = lipgloss.NewStyle()
	t.Focused.Card = lipgloss.NewStyle()

	t.Blurred.Base = lipgloss.NewStyle()
	t.Blurred.Card = lipgloss.NewStyle()

	// Focused selection indicator.
	t.Focused.SelectSelector = lipgloss.NewStyle().
		Foreground(lipgloss.Color("2")).
		Bold(true).
		SetString("› ")

	// Inactive selection indicator.
	t.Blurred.SelectSelector = lipgloss.NewStyle().
		Foreground(lipgloss.Color("8")).
		SetString("  ")

	// Focused option.
	t.Focused.Option = lipgloss.NewStyle().
		Foreground(lipgloss.Color("7"))

	// Inactive option.
	t.Blurred.Option = lipgloss.NewStyle().
		Foreground(lipgloss.Color("8"))

	// Respect NO_COLOR.
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		t.Focused.SelectSelector = lipgloss.NewStyle().
			SetString("> ")

		t.Blurred.SelectSelector = lipgloss.NewStyle().
			SetString("  ")

		t.Focused.Option = lipgloss.NewStyle()
		t.Blurred.Option = lipgloss.NewStyle()
	}

	return t
}

func Input(title string, value *string, placeholder string) error {
	err := huh.NewInput().
		Title(title).
		Value(value).
		Placeholder(placeholder).
		WithTheme(huh.ThemeFunc(promptTheme)).
		Run()

	if err != nil {
		return err
	}

	if value != nil && *value == "-" {
		*value = ""
	}

	return nil
}

func Select[T comparable](
	title string,
	value *T,
	options ...huh.Option[T],
) error {
	return huh.NewSelect[T]().
		Title(title).
		Options(options...).
		Value(value).
		WithTheme(huh.ThemeFunc(promptTheme)).
		Run()
}

func Confirm(title string, value *bool) error {
	return huh.NewConfirm().
		Title(title).
		Value(value).
		WithTheme(huh.ThemeFunc(promptTheme)).
		Run()
}
