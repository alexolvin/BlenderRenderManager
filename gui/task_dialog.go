package gui

import (
	"BlenderRenderManager/core"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// ShowTaskDialog opens a modal Task dialog.
func ShowTaskDialog(task *core.Task, blenderExe string, onDone func(bool, error)) {
	workTask := *task
	if workTask.Status == "" {
		workTask.Status = "New"
	}

	blendEntry := widget.NewEntry()
	blendEntry.SetText(workTask.BlendFile)

	startFrameEntry := widget.NewEntry()
	startFrameEntry.SetText(strconv.Itoa(workTask.StartFrame))

	endFrameEntry := widget.NewEntry()
	endFrameEntry.SetText(strconv.Itoa(workTask.EndFrame))

	schemeSelect := widget.NewSelect(core.ValidSchemes, func(s string) {
		workTask.Scheme = s
	})
	schemeSelect.SetSelected(workTask.Scheme)

	formatSelect := widget.NewSelect(core.ValidFormats, func(f string) {
		workTask.OutputFormat = f
	})
	formatSelect.SetSelected(workTask.OutputFormat)

	tmplEntry := widget.NewEntry()
	tmplEntry.SetText(workTask.FilenameTemplate)

	outFolderEntry := widget.NewEntry()
	outFolderEntry.SetText(workTask.OutputFolder)

	statusLabel := widget.NewLabel(workTask.Status)

	overwriteCheck := widget.NewCheck("Overwrite existing files", func(b bool) {
		workTask.OverwriteOnMatch = b
	})
	overwriteCheck.Checked = workTask.OverwriteOnMatch

	browseBlendBtn := widget.NewButton("Browse…", func() {
		showNativeFileDialog("Select Blend File", []string{"Blender Project", "*.blend", "All Files", "*.*"}, func(path string, ok bool) {
			if !ok || path == "" {
				return
			}
			blendEntry.SetText(path)
			// Automatic frame range detection
			if blenderExe != "" {
				go func() {
					s, e, ok := core.GetSceneFrameRange(blenderExe, path)
					if ok {
						startFrameEntry.SetText(strconv.Itoa(s))
						endFrameEntry.SetText(strconv.Itoa(e))
					}
				}()
			}
		})
	})

	getFramesBtn := widget.NewButton("Get from Blend file", func() {
		blend := blendEntry.Text
		if blenderExe == "" || blend == "" {
			return
		}
		go func() {
			s, e, ok := core.GetSceneFrameRange(blenderExe, blend)
			if ok {
				startFrameEntry.SetText(strconv.Itoa(s))
				endFrameEntry.SetText(strconv.Itoa(e))
			}
		}()
	})

	browseOutBtn := widget.NewButton("Browse…", func() {
		showNativeDirectoryDialog("Select Output Folder", nil, func(path string, ok bool) {
			if !ok || path == "" {
				return
			}
			outFolderEntry.SetText(path)
		})
	})

	form := widget.NewForm(
		widget.NewFormItem("Blend File", container.NewBorder(nil, nil, nil, browseBlendBtn, blendEntry)),
		widget.NewFormItem("First Frame", startFrameEntry),
		widget.NewFormItem("Last Frame", container.NewBorder(nil, nil, nil, getFramesBtn, endFrameEntry)),
		widget.NewFormItem("Scheme", schemeSelect),
		widget.NewFormItem("Template", tmplEntry),
		widget.NewFormItem("Format", formatSelect),
		widget.NewFormItem("Output Folder", container.NewBorder(nil, nil, nil, browseOutBtn, outFolderEntry)),
		widget.NewFormItem("Status", statusLabel),
		widget.NewFormItem("", overwriteCheck),
	)

	d := dialog.NewCustomConfirm("Rendering Task", "OK", "Cancel", container.NewVScroll(form), func(ok bool) {
		if !ok {
			onDone(false, nil)
			return
		}

		// Validation & Finalization logic
		workTask.BlendFile = blendEntry.Text
		workTask.FilenameTemplate = tmplEntry.Text
		workTask.OutputFolder = outFolderEntry.Text
		workTask.StartFrame, _ = strconv.Atoi(startFrameEntry.Text)
		workTask.EndFrame, _ = strconv.Atoi(endFrameEntry.Text)
		workTask.Scheme = schemeSelect.Selected
		workTask.OutputFormat = formatSelect.Selected
		workTask.OverwriteOnMatch = overwriteCheck.Checked

		tmpl := workTask.FilenameTemplate
		re := regexp.MustCompile(`\[0+\]`)
		if !re.MatchString(tmpl) {
			dialog.ShowError(fmt.Errorf("Filename Template must contain zeros in square brackets. Example: [0000]"), appWin.window)
			onDone(false, nil)
			return
		}

		*task = workTask

		base := filepath.Base(task.BlendFile)
		name := strings.TrimSuffix(base, filepath.Ext(base))
		if len(name) > 0 {
			name = strings.ToUpper(name[:1]) + strings.ToLower(name[1:])
		}

		fmtScheme := ""
		if i := strings.IndexByte(workTask.Scheme, '"'); i != -1 {
			if j := strings.IndexByte(workTask.Scheme[i+1:], '"'); j != -1 {
				fmtScheme = workTask.Scheme[i+1 : i+1+j]
			}
		}

		fmtExt := ""
		lc := strings.ToLower(task.OutputFormat)
		switch {
		case strings.Contains(lc, "exr-ml") || strings.Contains(lc, "multilayer"):
			fmtExt = "exr-ml"
		case strings.Contains(lc, "exr"):
			fmtExt = "exr"
		case strings.Contains(lc, "png"):
			fmtExt = "png"
		case strings.Contains(lc, "jpeg") || strings.Contains(lc, "jpg"):
			fmtExt = "jpg"
		case strings.Contains(lc, "tiff") || strings.Contains(lc, "tif"):
			fmtExt = "tif"
		default:
			fmtExt = lc
		}

		task.Name = fmt.Sprintf("%s (%d-%d)>%s %s", name, task.StartFrame, task.EndFrame, fmtScheme, fmtExt)
		onDone(true, nil)
	}, appWin.window)

	d.Resize(fyne.NewSize(600, 500))
	d.Show()
}
