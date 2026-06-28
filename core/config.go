package core

import (
	"encoding/json"
	"encoding/xml"
	"os"
	"path/filepath"
)

// Settings represents global GUI settings
type Settings struct {
	BlenderExe string `json:"blender_exe"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	X          int    `json:"x"`
	Y          int    `json:"y"`
}

type GlobalConfig struct {
	Settings *Settings           `json:"settings"`
	Projects map[string]*Project `json:"projects"`
	Order    []string            `json:"order"`
}

func ConfigFilePath() string {
	exePath, err := os.Executable()
	if err != nil {
		return "BlenderRenderManager.json"
	}
	return filepath.Join(filepath.Dir(exePath), "BlenderRenderManager.json")
}

func LoadGlobalConfig() GlobalConfig {
	cfg := GlobalConfig{
		Settings: &Settings{Width: 675, Height: 774, X: 78, Y: 78},
		Projects: make(map[string]*Project),
		Order:    []string{},
	}

	data, err := os.ReadFile(ConfigFilePath())
	if err != nil {
		return cfg
	}

	// Temporary structure to handle migration
	type LegacyConfig struct {
		Settings *Settings           `json:"settings"`
		Profiles map[string]*Task    `json:"profiles"`
		Projects map[string]*Project `json:"projects"`
		Order    []string            `json:"order"`
	}

	var legacy LegacyConfig
	if err := json.Unmarshal(data, &legacy); err != nil {
		return cfg
	}

	cfg.Settings = legacy.Settings
	cfg.Order = legacy.Order
	cfg.Projects = legacy.Projects

	// Migration: if we have Profiles but no Projects, convert them
	if len(legacy.Profiles) > 0 && len(cfg.Projects) == 0 {
		cfg.Projects = make(map[string]*Project)
		for name, task := range legacy.Profiles {
			cfg.Projects[name] = &Project{
				Name:     name,
				Tasks:    []*Task{},
				LastTask: task,
			}
		}
	}

	if cfg.Projects == nil {
		cfg.Projects = make(map[string]*Project)
	}

	if cfg.Settings.Width < 400 {
		cfg.Settings.Width = 675
	}
	if cfg.Settings.Height < 400 {
		cfg.Settings.Height = 774
	}
	return cfg
}

func SaveGlobalConfig(cfg GlobalConfig) {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err == nil {
		os.WriteFile(ConfigFilePath(), data, 0644)
	}
}


// GetAppVersion parses app.manifest in the executable's directory
func GetAppVersion() string {
	type AssemblyIdentity struct {
		Version string `xml:"version,attr"`
		Name    string `xml:"name,attr"`
	}
	type Assembly struct {
		Identity AssemblyIdentity `xml:"assemblyIdentity"`
	}

	exePath, err := os.Executable()
	if err != nil {
		return "1.0.0.0"
	}
	manifestPath := filepath.Join(filepath.Dir(exePath), "app.manifest")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return "1.0.0.0" // fallback
	}

	var root Assembly
	if err := xml.Unmarshal(data, &root); err != nil {
		return "1.0.0.0"
	}
	if root.Identity.Version != "" {
		return root.Identity.Version
	}
	return "1.0.0.0"
}
