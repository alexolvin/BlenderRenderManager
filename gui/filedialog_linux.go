//go:build linux

package gui

import (
	"github.com/ncruces/zenity"
)

// showNativeFileDialog opens a native file selection dialog using zenity (Linux).
func showNativeFileDialog(title string, filters []string, onSelected func(string, bool)) {
	go func() {
		var zFilters zenity.FileFilters
		for i := 0; i < len(filters); i += 2 {
			if i+1 < len(filters) {
				zFilters = append(zFilters, zenity.FileFilter{
					Name:     filters[i],
					Patterns: []string{filters[i+1]},
				})
			}
		}

		filename, err := zenity.SelectFile(
			zenity.Title(title),
			zFilters.New(),
		)

		if err != nil {
			onSelected("", false)
			return
		}
		onSelected(filename, true)
	}()
}

// showNativeDirectoryDialog opens a native folder selection dialog using zenity (Linux).
func showNativeDirectoryDialog(title string, filters []string, onSelected func(string, bool)) {
	go func() {
		var zFilters zenity.FileFilters
		for i := 0; i < len(filters); i += 2 {
			if i+1 < len(filters) {
				zFilters = append(zFilters, zenity.FileFilter{
					Name:     filters[i],
					Patterns: []string{filters[i+1]},
				})
			}
		}

		filename, err := zenity.SelectFile(
			zenity.Title(title),
			zenity.Directory,
			zFilters.New(),
		)

		if err != nil {
			onSelected("", false)
			return
		}
		onSelected(filename, true)
	}()
}
