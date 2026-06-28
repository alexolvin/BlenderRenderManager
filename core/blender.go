package core

import (
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// FormatMap maps our format strings to the Blender -F flag values.
var FormatMap = map[string]string{
	"Joint Photographic Experts Group (JPEG)": "JPEG",
	"Portable Network Graphics (PNG)":         "PNG",
	"Tagged Image File Format (TIFF)":         "TIFF",
	"High Dynamic Range Image Format (EXR)":   "OPEN_EXR",
	"Multilayer High Range Format (EXR-ML)":   "OPEN_EXR_MULTILAYER",
}

// RenderSingleFrame calls blender in background mode to render one frame.
func RenderSingleFrame(blenderExe, blendFile string, frame int, outputPath, outputFormat string) bool {
	blenderFormat, ok := FormatMap[outputFormat]
	if !ok {
		blenderFormat = "PNG"
	}

	cmd := exec.Command(
		blenderExe,
		"-b", blendFile,
		"-o", outputPath,
		"-F", blenderFormat,
		"-f", fmt.Sprintf("%d", frame),
	)
	setHideWindow(cmd)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return false
	}
	// Blender is considered successful if it produced output containing "Blender quit"
	// or exited with code 0.
	return strings.Contains(string(out), "Blender quit") || cmd.ProcessState.ExitCode() == 0
}

// GetSceneFrameRange queries a .blend file for its frame range using Blender's Python API.
func GetSceneFrameRange(blenderExe, blendFile string) (start, end int, ok bool) {
	const marker = "___FR___"
	expr := fmt.Sprintf(
		`import bpy; scene = bpy.context.scene; print(f"%s{scene.frame_start}|{scene.frame_end}%s")`,
		marker, marker,
	)

	cmd := exec.Command(blenderExe, "-b", blendFile, "--python-expr", expr, "--python-exit-code", "0")
	setHideWindow(cmd)

	// Give blender at most 15 seconds to respond.
	done := make(chan struct{})
	var output []byte
	var runErr error

	go func() {
		output, runErr = cmd.CombinedOutput()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(15 * time.Second):
		cmd.Process.Kill()
		return 0, 0, false
	}

	if runErr != nil && len(output) == 0 {
		return 0, 0, false
	}

	for _, line := range strings.Split(string(output), "\n") {
		if strings.Contains(line, marker) {
			parts := strings.Split(line, marker)
			if len(parts) >= 2 {
				inner := parts[1]
				if strings.Contains(inner, "|") {
					sp := strings.Split(inner, "|")
					if len(sp) == 2 {
						var s, e int
						if _, err := fmt.Sscanf(strings.TrimSpace(sp[0]), "%d", &s); err == nil {
							if _, err2 := fmt.Sscanf(strings.TrimSpace(sp[1]), "%d", &e); err2 == nil {
								return s, e, true
							}
						}
					}
				}
			}
		}
	}
	return 0, 0, false
}
