//go:build !linux

package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// newScaledTheme returns the default theme unchanged on non-Linux platforms.
func newScaledTheme() fyne.Theme {
	return theme.DefaultTheme()
}
