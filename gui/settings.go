package gui

import (
	"BlenderRenderManager/core"
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// ShowSettingsDialog opens a modal Settings dialog.
func ShowSettingsDialog(cfg core.Settings, onSave func(core.Settings, bool)) {
	result := cfg // work on a copy

	exeEntry := widget.NewEntry()
	exeEntry.SetText(cfg.BlenderExe)

	browseBtn := widget.NewButton("Browse…", func() {
		showNativeFileDialog("Select Blender Executable", []string{"Blender Executable", "blender.exe", "All Files", "*.*"}, func(path string, ok bool) {
			if ok && path != "" {
				exeEntry.SetText(path)
			}
		})
	})

	aboutLabel := widget.NewLabel(fmt.Sprintf("Blender Render Manager v%s\n"+
		"Copyright (c) 2026 Alex Olvin (alex.olvin@gmail.com)\n"+
		"Concept by Mray (city.chief.architect@gmail.com)\n"+
		"Licensed under the MIT License.", core.GetAppVersion()))
	aboutLabel.Wrapping = fyne.TextWrapWord

	content := container.NewVBox(
		widget.NewLabelWithStyle("Global Blender Executable", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewBorder(nil, nil, nil, browseBtn, exeEntry),
		widget.NewSeparator(),
		widget.NewLabelWithStyle("About", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		aboutLabel,
	)

	d := dialog.NewCustomConfirm("Settings", "OK", "Cancel", content, func(ok bool) {
		if ok {
			result.BlenderExe = exeEntry.Text
			onSave(result, true)
		} else {
			onSave(cfg, false)
		}
	}, appWin.window)

	d.Resize(fyne.NewSize(500, 300))
	d.Show()
}
