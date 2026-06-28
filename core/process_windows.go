//go:build windows

package core

import (
	"os/exec"
	"syscall"
)

// setHideWindow hides the console window when spawning Blender on Windows.
func setHideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}

// KillBlender terminates all Blender processes on Windows.
func KillBlender() {
	exec.Command("taskkill", "/F", "/IM", "blender.exe", "/T").Run()
}

// ShutdownPC shuts down the machine on Windows.
func ShutdownPC() {
	exec.Command("shutdown", "/s", "/t", "0", "/f").Run()
}

// OpenFolder opens a directory in the file explorer.
func OpenFolder(folder string) {
	exec.Command("explorer", folder).Run()
}
