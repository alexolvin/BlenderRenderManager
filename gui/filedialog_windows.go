//go:build windows

package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"strings"
)

func uriToPath(uri fyne.URI) string {
	s := uri.String()
	if strings.HasPrefix(s, "file://") {
		return s[7:]
	}
	return s
}

func uriReadCloserToPath(reader fyne.URIReadCloser) string {
	return uriToPath(reader.URI())
}

// showNativeFileDialog opens a file selection dialog using Fyne (zenity not available on Windows).
func showNativeFileDialog(title string, filters []string, onSelected func(string, bool)) {
	d := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err != nil || reader == nil {
			onSelected("", false)
			return
		}
		onSelected(uriReadCloserToPath(reader), true)
	}, appWin.window)
	d.Show()
}

// showNativeDirectoryDialog opens a folder selection dialog using Fyne (zenity not available on Windows).
func showNativeDirectoryDialog(title string, filters []string, onSelected func(string, bool)) {
	d := dialog.NewFolderOpen(func(uri fyne.ListableURI, err error) {
		if err != nil || uri == nil {
			onSelected("", false)
			return
		}
		onSelected(uriToPath(uri), true)
	}, appWin.window)
	d.Show()
}
