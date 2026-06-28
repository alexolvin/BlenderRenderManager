package gui

import (
	"BlenderRenderManager/core"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// AppWindow holds all UI control references and app state.
type AppWindow struct {
	fyneApp fyne.App
	window  fyne.Window

	pm        *core.ProjectManager
	globalCfg core.GlobalConfig
	cfg       *core.Settings
	stopCh    chan struct{}
	mu        sync.Mutex
	running   bool
	isLoading bool

	projectSelect *widget.Select
	taskTable     *widget.Table
	tasks         []*core.Task
	currentTask   *core.Task
	selectedRow   int

	btnNewTask   *widget.Button
	btnDuplicate *widget.Button
	btnEditTask  *widget.Button
	btnMoveUp    *widget.Button
	btnMoveDown  *widget.Button
	btnDelete    *widget.Button

	shutdownCheck *widget.Check
	progressBar   *widget.ProgressBar
	progressLabel *widget.Label
	btnStart      *widget.Button
	btnStop       *widget.Button
	btnOpenOutput *widget.Button
}

var appWin *AppWindow

// RunMainWindow creates and runs the Fyne main window.
func RunMainWindow(lightIcon, darkIcon fyne.Resource) {
	a := app.New()

	// Apply a theme that scales all font sizes and UI metrics to match
	// the system font scaling (GNOME text-scaling-factor, GDK_DPI_SCALE, etc.).
	a.Settings().SetTheme(newScaledTheme())

	w := a.NewWindow(fmt.Sprintf("Blender Render Manager (v.%s)", core.GetAppVersion()))

	globalCfg := core.LoadGlobalConfig()
	pm := core.NewProjectManager(&globalCfg)

	app := &AppWindow{
		fyneApp:   a,
		window:    w,
		pm:        pm,
		globalCfg: globalCfg,
		cfg:       globalCfg.Settings,
	}
	appWin = app

	// Icons: Dynamic theme switching
	updateIcon := func() {
		if a.Settings().ThemeVariant() == theme.VariantDark {
			a.SetIcon(darkIcon)
		} else {
			a.SetIcon(lightIcon)
		}
	}

	updateIcon() // Initial icon
	settingsCh := make(chan fyne.Settings)
	a.Settings().AddChangeListener(settingsCh)
	go func() {
		for range settingsCh {
			updateIcon()
		}
	}()

	app.initUI()
	w.SetOnClosed(func() {
		size := w.Canvas().Size()
		app.globalCfg.Settings.Width = int(size.Width)
		app.globalCfg.Settings.Height = int(size.Height)
		core.SaveGlobalConfig(app.globalCfg)
	})
	w.ShowAndRun()
}

func (app *AppWindow) initUI() {
	projectNames := app.pm.ListNames()

	app.projectSelect = widget.NewSelect(projectNames, func(name string) {
		app.saveCurrentToProject()
		app.loadProject(name)
	})

	addProjectBtn := widget.NewButton("+", app.onAddProject)
	renameProjectBtn := widget.NewButton("E", app.onRenameProject)
	deleteProjectBtn := widget.NewButton("X", app.onDeleteProject)

	projectBar := container.NewBorder(nil, nil, nil, container.NewHBox(addProjectBtn, renameProjectBtn, deleteProjectBtn), app.projectSelect)

	// Rendering Queue Table
	app.taskTable = widget.NewTable(
		func() (int, int) {
			return len(app.tasks), 2
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("Cell content placeholder")
		},
		func(i widget.TableCellID, o fyne.CanvasObject) {
			if i.Row >= len(app.tasks) {
				return
			}
			t := app.tasks[i.Row]
			label := o.(*widget.Label)
			if i.Col == 0 {
				label.SetText(t.Name)
			} else {
				label.SetText(t.Status)
				if t.Status == "Rendering" {
					label.Alignment = fyne.TextAlignCenter
					label.TextStyle = fyne.TextStyle{Bold: true}
				} else {
					label.TextStyle = fyne.TextStyle{}
				}
			}
		},
	)
	app.taskTable.SetColumnWidth(0, 250)
	app.taskTable.SetColumnWidth(1, 80)

	app.btnNewTask = widget.NewButton("New Task", app.onNewTask)
	app.btnEditTask = widget.NewButton("Edit Task", app.onEditTask)
	app.btnDuplicate = widget.NewButton("Duplicate", app.onDuplicateTask)
	app.btnOpenOutput = widget.NewButton("Open Output", app.onOpenOutput)
	app.btnMoveUp = widget.NewButton("Move Up", app.onMoveUp)
	app.btnMoveDown = widget.NewButton("Move Down", app.onMoveDown)
	app.btnDelete = widget.NewButton("Delete", app.onDeleteTask)

	app.updateQueueButtons(-1)

	app.taskTable.OnSelected = func(id widget.TableCellID) {
		app.selectedRow = id.Row
		app.updateQueueButtons(id.Row)
	}
	app.taskTable.OnUnselected = func(id widget.TableCellID) {
		app.selectedRow = -1
		app.updateQueueButtons(-1)
	}

	sidebar := container.NewVBox(
		app.btnNewTask,
		app.btnEditTask,
		app.btnDuplicate,
		app.btnOpenOutput,
		app.btnMoveUp,
		app.btnMoveDown,
		app.btnDelete,
	)

	queueSection := container.NewBorder(nil, nil, nil, sidebar, app.taskTable)

	// Progress Section
	app.progressLabel = widget.NewLabel("Ready")
	app.progressBar = widget.NewProgressBar()
	app.progressBar.Min = 0
	app.progressBar.Max = 100

	app.shutdownCheck = widget.NewCheck("Shutdown PC after finishing", func(b bool) {
		app.saveCurrentToProject()
	})

	progressSection := container.NewVBox(
		app.progressLabel,
		app.progressBar,
		app.shutdownCheck,
	)

	// Footer Buttons
	app.btnStart = widget.NewButtonWithIcon("Start Rendering", nil, app.onStart)
	app.btnStop = widget.NewButton("Stop", app.onStop)
	app.btnStop.Disable()
	settingsBtn := widget.NewButton("Settings", app.onOpenSettings)
	closeBtn := widget.NewButton("Close", func() { app.window.Close() })

	footer := container.New(layout.NewGridLayout(4), app.btnStart, app.btnStop, settingsBtn, closeBtn)

	mainContent := container.NewBorder(
		container.NewVBox(widget.NewLabelWithStyle("Project", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), projectBar),
		footer,
		nil,
		nil,
		container.NewVSplit(queueSection, progressSection),
	)

	app.window.SetContent(mainContent)
	app.window.Resize(fyne.NewSize(float32(app.cfg.Width), float32(app.cfg.Height)))

	if len(projectNames) > 0 {
		app.projectSelect.SetSelected(projectNames[0])
	}
}

// ─────────────────────── Project helpers ──────────────────────────────────

func (app *AppWindow) loadProject(name string) {
	app.isLoading = true
	defer func() { app.isLoading = false }()

	p := app.pm.Get(name)
	if p == nil {
		return
	}

	app.tasks = p.Tasks
	app.taskTable.Refresh()
}

func (app *AppWindow) saveCurrentToProject() {
	if app.isLoading {
		return
	}
	name := app.projectSelect.Selected
	p := app.pm.Get(name)
	if p == nil {
		return
	}
	p.Tasks = app.tasks
	app.pm.UpdateConfig(&app.globalCfg)
	core.SaveGlobalConfig(app.globalCfg)
}

// ─────────────────────── Project actions ──────────────────────────────────

func (app *AppWindow) onAddProject() {
	inputDialog("Add Project", "Enter project name:", "", func(name string, ok bool) {
		if !ok || name == "" {
			return
		}
		if app.pm.Get(name) != nil {
			dialog.ShowError(fmt.Errorf("Project already exists"), app.window)
			return
		}
		app.pm.Add(name)
		app.projectSelect.Options = app.pm.ListNames()
		app.projectSelect.SetSelected(name)
		app.saveCurrentToProject()
	})
}

func (app *AppWindow) onRenameProject() {
	old := app.projectSelect.Selected
	inputDialog("Rename Project", "New name:", old, func(name string, ok bool) {
		if !ok || name == "" || name == old {
			return
		}
		if app.pm.Get(name) != nil {
			dialog.ShowError(fmt.Errorf("Project already exists"), app.window)
			return
		}
		app.pm.Rename(old, name)
		app.projectSelect.Options = app.pm.ListNames()
		app.projectSelect.SetSelected(name)
		app.saveCurrentToProject()
	})
}

func (app *AppWindow) onDeleteProject() {
	if len(app.pm.ListNames()) <= 1 {
		dialog.ShowError(fmt.Errorf("Cannot delete the last project"), app.window)
		return
	}
	name := app.projectSelect.Selected

	confirmDialog("Confirm Delete", fmt.Sprintf("Delete project '%s'?", name), func(ok bool) {
		if !ok {
			return
		}
		app.pm.Delete(name)
		app.pm.UpdateConfig(&app.globalCfg)
		core.SaveGlobalConfig(app.globalCfg)
		app.projectSelect.Options = app.pm.ListNames()
		app.projectSelect.SetSelected(app.pm.ListNames()[0])
	})
}

// ─────────────────────── Queue actions ──────────────────────────────────

func (app *AppWindow) updateQueueButtons(row int) {
	hasSelection := row >= 0 && row < len(app.tasks)

	app.btnEditTask.Disable()
	app.btnDuplicate.Disable()
	app.btnDelete.Disable()
	app.btnOpenOutput.Disable()
	app.btnMoveUp.Disable()
	app.btnMoveDown.Disable()

	if hasSelection {
		app.btnEditTask.Enable()
		app.btnDuplicate.Enable()
		app.btnDelete.Enable()
		app.btnOpenOutput.Enable()
		if row > 0 {
			app.btnMoveUp.Enable()
		}
		if row < len(app.tasks)-1 {
			app.btnMoveDown.Enable()
		}
	}
}

func (app *AppWindow) getSelectedRow() int {
	return app.selectedRow
}

func (app *AppWindow) onOpenOutput() {
	idx := app.getSelectedRow()
	if idx < 0 || idx >= len(app.tasks) {
		return
	}
	task := app.tasks[idx]
	if task.OutputFolder == "" {
		return
	}
	core.OpenFolder(task.OutputFolder)
}

func (app *AppWindow) onNewTask() {
	p := app.pm.Get(app.projectSelect.Selected)
	if p == nil {
		return
	}
	if app.globalCfg.Settings.BlenderExe == "" {
		app.onOpenSettings()
		return
	}
	newTask := *p.LastTask
	newTask.Status = "New"
	ShowTaskDialog(&newTask, app.globalCfg.Settings.BlenderExe, func(ok bool, err error) {
		if ok {
			p.Tasks = append(p.Tasks, &newTask)
			p.LastTask = &newTask
			app.tasks = p.Tasks
			app.taskTable.Refresh()
			app.saveCurrentToProject()
		}
	})
}

func (app *AppWindow) onEditTask() {
	idx := app.getSelectedRow()
	if idx < 0 || idx >= len(app.tasks) {
		return
	}
	if app.globalCfg.Settings.BlenderExe == "" {
		app.onOpenSettings()
		return
	}
	task := *app.tasks[idx]
	ShowTaskDialog(&task, app.globalCfg.Settings.BlenderExe, func(ok bool, err error) {
		if ok {
			task.Status = "New"
			app.tasks[idx] = &task
			app.taskTable.Refresh()
			app.saveCurrentToProject()
		}
	})
}

func (app *AppWindow) onDuplicateTask() {
	idx := app.getSelectedRow()
	if idx < 0 || idx >= len(app.tasks) {
		return
	}
	if app.globalCfg.Settings.BlenderExe == "" {
		app.onOpenSettings()
		return
	}
	task := *app.tasks[idx]
	task.Status = "New"
	ShowTaskDialog(&task, app.globalCfg.Settings.BlenderExe, func(ok bool, err error) {
		if ok {
			app.tasks = append(app.tasks, &task)
			app.taskTable.Refresh()
			app.saveCurrentToProject()
		}
	})
}

func (app *AppWindow) onMoveUp() {
	idx := app.getSelectedRow()
	if idx <= 0 || idx >= len(app.tasks) {
		return
	}
	app.tasks[idx], app.tasks[idx-1] = app.tasks[idx-1], app.tasks[idx]
	app.taskTable.Refresh()
	app.taskTable.Select(widget.TableCellID{Row: idx - 1, Col: 0})
	app.saveCurrentToProject()
}

func (app *AppWindow) onMoveDown() {
	idx := app.getSelectedRow()
	if idx < 0 || idx >= len(app.tasks)-1 {
		return
	}
	app.tasks[idx], app.tasks[idx+1] = app.tasks[idx+1], app.tasks[idx]
	app.taskTable.Refresh()
	app.taskTable.Select(widget.TableCellID{Row: idx + 1, Col: 0})
	app.saveCurrentToProject()
}

func (app *AppWindow) onDeleteTask() {
	idx := app.getSelectedRow()
	if idx < 0 || idx >= len(app.tasks) {
		return
	}
	task := app.tasks[idx]
	confirmDialog("Confirm Delete", fmt.Sprintf("Delete task '%s'?", task.Name), func(ok bool) {
		if ok {
			app.tasks = append(app.tasks[:idx], app.tasks[idx+1:]...)
			app.taskTable.Refresh()
			app.saveCurrentToProject()
		}
	})
}

// ─────────────────────── Render ───────────────────────────────────────────

func (app *AppWindow) onStart() {
	app.saveCurrentToProject()
	p := app.pm.Get(app.projectSelect.Selected)
	if p == nil {
		return
	}

	if app.globalCfg.Settings.BlenderExe == "" {
		app.setStatus("Blender executable not set in Settings.", true)
		return
	}

	app.setStatus("", false)
	app.btnStart.Disable()
	app.btnStop.Enable()

	app.mu.Lock()
	app.stopCh = make(chan struct{})
	app.running = true
	app.mu.Unlock()

	go app.queueLoop(p)
}

func (app *AppWindow) onStop() {
	app.mu.Lock()
	if app.stopCh != nil {
		select {
		case <-app.stopCh:
		default:
			close(app.stopCh)
		}
	}
	app.mu.Unlock()
	core.KillBlender()
}

func (app *AppWindow) queueLoop(p *core.Project) {
	// Флаг, который остаётся true ТОЛЬКО если цикл завершился естественно
	// (все задачи успешно обработаны, без прерываний и ошибок)
	naturallyCompleted := true

	for _, task := range p.Tasks {
		if task.Status == "Completed" {
			continue
		}
		if task.Status != "New" && task.Status != "Error" && task.Status != "Cancelled" {
			continue
		}

		app.currentTask = task
		task.Status = "Rendering"
		app.taskTable.Refresh()

		err := app.renderTask(task)
		if err != nil {
			if strings.Contains(err.Error(), "interrupted") {
				task.Status = "Cancelled"
			} else {
				task.Status = "Error"
			}
			app.taskTable.Refresh()

			if task.Status == "Error" {
				app.setStatus(fmt.Sprintf("Task '%s' failed: %v", task.Name, err), true)
			}

			app.saveCurrentToProject()

			// ← Здесь было прерывание (ошибка или interrupted) → shutdown НЕ нужен
			naturallyCompleted = false
			break
		}

		task.Status = "Completed"
		app.taskTable.Refresh()
		app.saveCurrentToProject()

		// Проверка остановки пользователем после успешного выполнения задачи
		select {
		case <-app.stopCh:
			app.renderFinished("Rendering interrupted by user")
			naturallyCompleted = false
			return
		default:
		}
	}

	// Сюда попадаем ТОЛЬКО при естественном завершении всего цикла
	app.renderFinished("All tasks processed.")

	// Shutdown теперь срабатывает ИСКЛЮЧИТЕЛЬНО при естественном завершении
	if naturallyCompleted && app.shutdownCheck.Checked {
		core.ShutdownPC()
	}
}

func (app *AppWindow) renderTask(p *core.Task) error {
	actions := core.ParseScheme(p.Scheme, p.StartFrame, p.EndFrame)
	total := len(actions)

	send := func(frame int, text string, pct float64, isErr, done bool) {
		label := fmt.Sprintf("Task: %s | Frame %d — %s (%d%%)", p.Name, frame, text, int(pct*100))
		if done {
			label = fmt.Sprintf("Task '%s' Done (100%%)", p.Name)
		}
		app.progressLabel.SetText(label)
		app.progressBar.SetValue(pct * 100)
		if isErr {
			app.setStatus(text, true)
		}
	}

	for idx, action := range actions {
		select {
		case <-app.stopCh:
			p.Status = "Cancelled"
			return fmt.Errorf("interrupted by user")
		default:
		}

		pct := float64(idx+1) / float64(total)
		label := fmt.Sprintf("%sing frame %d…", strings.Title(action.Type), action.Frame)
		send(action.Frame, label, pct, false, false)

		if action.Type == "render" {
			filenameForBlender := blenderFormatName(p.FilenameTemplate)
			fullPathForBlender := filepath.Join(p.OutputFolder, filenameForBlender)

			ok := core.RenderSingleFrame(app.globalCfg.Settings.BlenderExe, p.BlendFile, action.Frame, fullPathForBlender, p.OutputFormat)
			if !ok {
				return fmt.Errorf("error rendering frame %d", action.Frame)
			}

		} else if action.Type == "copy" {
			srcFrame := action.SourceFrame
			srcFiles := getFrameFiles(p.OutputFolder, p.FilenameTemplate, srcFrame)
			if len(srcFiles) == 0 {
				continue
			}
			for _, src := range srcFiles {
				ext := filepath.Ext(src)
				dstName := formatFrameName(p.FilenameTemplate, action.Frame) + ext
				dst := filepath.Join(p.OutputFolder, dstName)
				if !p.OverwriteOnMatch {
					dst = uniquePath(dst)
				}
				copyFile(src, dst)
			}
		}
	}

	send(p.EndFrame, "Done", 1.0, false, true)
	return nil
}

func (app *AppWindow) renderFinished(msg string) {
	app.btnStart.Enable()
	app.btnStop.Disable()
	app.mu.Lock()
	app.running = false
	app.mu.Unlock()
	app.setStatus(msg, false)
}

func (app *AppWindow) setStatus(msg string, isErr bool) {
	if msg == "" {
		app.progressLabel.SetText("Ready")
	} else {
		app.progressLabel.SetText(msg)
	}
}

// ─────────────────────── Settings ─────────────────────────────────────────

func (app *AppWindow) onOpenSettings() {
	ShowSettingsDialog(*app.cfg, func(newCfg core.Settings, ok bool) {
		if ok {
			*app.cfg = newCfg
			core.SaveGlobalConfig(app.globalCfg)
		}
	})
}

// ─────────────────────── File helpers ─────────────────────────────────────

var regexPad = regexp.MustCompile(`#?\[0+\]`)

func formatFrameName(template string, frame int) string {
	return regexPad.ReplaceAllStringFunc(template, func(match string) string {
		match = strings.TrimPrefix(match, "#")
		width := len(match) - 2
		return fmt.Sprintf("%0*d", width, frame)
	})
}

var blenderPadRe = regexp.MustCompile(`#?\[0+\]`)

func blenderFormatName(template string) string {
	return blenderPadRe.ReplaceAllStringFunc(template, func(match string) string {
		match = strings.TrimPrefix(match, "#")
		width := len(match) - 2
		return strings.Repeat("#", width)
	})
}

func getFrameFiles(folder, template string, frame int) []string {
	base := formatFrameName(template, frame)
	basePath := filepath.Join(folder, base)
	var files []string
	for _, ext := range []string{".png", ".exr", ".jpg", ".jpeg", ".tif", ".tiff"} {
		p := basePath + ext
		if _, err := os.Stat(p); err == nil {
			files = append(files, p)
		}
	}
	return files
}

func uniquePath(dst string) string {
	if _, err := os.Stat(dst); err != nil {
		return dst
	}
	ext := filepath.Ext(dst)
	base := strings.TrimSuffix(dst, ext)
	for i := 1; ; i++ {
		candidate := fmt.Sprintf("%s-%d%s", base, i, ext)
		if _, err := os.Stat(candidate); err != nil {
			return candidate
		}
	}
}

func copyFile(src, dst string) error {
	os.MkdirAll(filepath.Dir(dst), 0755)
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
