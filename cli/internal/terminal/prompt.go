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

	// Keep the selection cue readable without color.
	t.Focused.SelectSelector = lipgloss.NewStyle().
		Foreground(accentColor).
		Bold(true).
		SetString("> ")

	// Inactive selection indicator.
	t.Blurred.SelectSelector = lipgloss.NewStyle().
		Foreground(dimColor).
		SetString("  ")

	// Emphasize the active option and keep inactive options secondary.
	t.Focused.Option = lipgloss.NewStyle().Bold(true)

	// Inactive option.
	t.Blurred.Option = lipgloss.NewStyle().
		Foreground(dimColor)

	// Respect NO_COLOR.
	if !colorEnabled(os.Stdout) {
		t.Focused.SelectSelector = lipgloss.NewStyle().SetString("> ")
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
