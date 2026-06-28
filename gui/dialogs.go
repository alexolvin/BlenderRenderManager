package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// inputDialog shows a modal dialog with a single text input.
func inputDialog(title, prompt, initial string, onConfirm func(string, bool)) {
	entry := widget.NewEntry()
	entry.SetText(initial)

	items := []*widget.FormItem{
		widget.NewFormItem(prompt, entry),
	}

	d := dialog.NewForm(title, "OK", "Cancel", items, func(ok bool) {
		if ok {
			onConfirm(entry.Text, true)
		} else {
			onConfirm("", false)
		}
	}, appWin.window)

	d.Resize(fyne.NewSize(400, 150))
	d.Show()
}

// confirmDialog shows a modal confirmation dialog.
func confirmDialog(title, message string, onConfirm func(bool)) {
	d := dialog.NewConfirm(title, message, onConfirm, appWin.window)
	d.Show()
}
