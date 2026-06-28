package core

// No imports needed for file I/O here anymore

var ValidSchemes = []string{
	`"1" 0 (every frame)`,
	`"1.5" 0, 1→2 (every frame, every other frame)`,
	`"1.5" 0→1, 2 ( every other frame, every frame)`,
	`"2" 0→1 (every other frame)`,
	`"2.5" 0→1→2, 3→4 (every third frame, every other frame)`,
	`"2.5" 0→1, 2→3→4 (every other frame, every third frame)`,
	`"3" 0→1→2 (every third frame)`,
	`"3.5" 0→1→2→3, 4→5→6 (every fourth frame, every third frame)`,
	`"3.5" 0→1→2, 3→4→5→6 (every third frame, every fourth frame)`,
	`"4" 0→1→2→3 (every fourth frame)`,
}

var ValidFormats = []string{
	"Joint Photographic Experts Group (JPEG)",
	"Portable Network Graphics (PNG)",
	"Tagged Image File Format (TIFF)",
	"High Dynamic Range Image Format (EXR)",
	"Multilayer High Range Format (EXR-ML)",
}

// Project holds a list of rendering tasks.
type Task struct {
	Name             string `json:"name"` // Display name (blend file name)
	Status           string `json:"status"`
	StartFrame       int    `json:"start_frame"`
	EndFrame         int    `json:"end_frame"`
	Scheme           string `json:"scheme"`
	BlendFile        string `json:"blend_file"`
	OutputFolder     string `json:"output_folder"`
	FilenameTemplate string `json:"filename_template"`
	OverwriteOnMatch bool   `json:"overwrite_on_match"`
	OutputFormat     string `json:"output_format"`
}

type Project struct {
	Name     string  `json:"name"`
	Tasks    []*Task `json:"tasks"`
	LastTask *Task   `json:"last_task"` // Last used values for "New Task"
}

func DefaultProject(name string) Project {
	last := &Task{
		StartFrame:       0,
		EndFrame:         100,
		Scheme:           ValidSchemes[0],
		FilenameTemplate: "Scene #[0000]",
		OutputFormat:     "Portable Network Graphics (PNG)",
	}
	return Project{
		Name:     name,
		Tasks:    []*Task{},
		LastTask: last,
	}
}

func (t *Task) Validate() []string {
	var errs []string
	if t.BlendFile == "" {
		errs = append(errs, "Blend file is not specified.")
	}
	if t.StartFrame < 0 {
		errs = append(errs, "Start frame must be >= 0.")
	}
	if t.EndFrame < t.StartFrame {
		errs = append(errs, "End frame cannot be less than start frame.")
	}
	if t.OutputFolder == "" {
		errs = append(errs, "Output folder is not specified.")
	}
	validFmt := false
	for _, f := range ValidFormats {
		if f == t.OutputFormat {
			validFmt = true
			break
		}
	}
	if !validFmt {
		errs = append(errs, "Invalid output format.")
	}
	return errs
}

// ProjectManager handles loading/saving проекта.
type ProjectManager struct {
	Projects map[string]*Project
	// preserve insertion order
	Order []string
}

func NewProjectManager(cfg *GlobalConfig) *ProjectManager {
	pm := &ProjectManager{
		Projects: cfg.Projects,
		Order:    cfg.Order,
	}
	if pm.Projects == nil {
		pm.Projects = make(map[string]*Project)
	}
	if len(pm.Projects) == 0 {
		def := DefaultProject("Default")
		pm.Projects["Default"] = &def
		pm.Order = []string{"Default"}
	}
	return pm
}

// UpdateConfig Updates the config struct before saving
func (pm *ProjectManager) UpdateConfig(cfg *GlobalConfig) {
	cfg.Projects = pm.Projects
	cfg.Order = pm.Order
}

func (pm *ProjectManager) ListNames() []string {
	return pm.Order
}

func (pm *ProjectManager) Get(name string) *Project {
	return pm.Projects[name]
}

func (pm *ProjectManager) Add(name string) {
	if _, exists := pm.Projects[name]; exists {
		return
	}
	p := DefaultProject(name)
	pm.Projects[name] = &p
	pm.Order = append(pm.Order, name)
}

func (pm *ProjectManager) Rename(old, new string) {
	if p, ok := pm.Projects[old]; ok {
		p.Name = new
		pm.Projects[new] = p
		delete(pm.Projects, old)
		for i, n := range pm.Order {
			if n == old {
				pm.Order[i] = new
				break
			}
		}
	}
}

func (pm *ProjectManager) Delete(name string) {
	delete(pm.Projects, name)
	for i, n := range pm.Order {
		if n == name {
			pm.Order = append(pm.Order[:i], pm.Order[i+1:]...)
			break
		}
	}
}

