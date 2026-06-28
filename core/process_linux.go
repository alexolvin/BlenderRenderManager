//go:build linux

package core

import "os/exec"

// setHideWindow is a no-op on Linux — there's no console window to hide.
func setHideWindow(cmd *exec.Cmd) {
	// nothing to do
}

// KillBlender terminates all Blender processes on Linux.
func KillBlender() {
	exec.Command("pkill", "-f", "blender").Run()
}

// ShutdownPC shuts down the machine on Linux.
func ShutdownPC() {
	exec.Command("shutdown", "-h", "now").Run()
}

// OpenFolder opens a directory in the file manager.
func OpenFolder(folder string) {
	exec.Command("xdg-open", folder).Run()
}
