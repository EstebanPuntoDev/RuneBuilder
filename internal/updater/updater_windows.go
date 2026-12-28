//go:build windows

package updater

import (
	"os/exec"

	"golang.org/x/sys/windows"
)

// LaunchUpdatedProcess starts the newly updated RuneBuilder executable (or installer).
func LaunchUpdatedProcess(launchPath string, isInstaller bool) error {
	if isInstaller {
		verb, _ := windows.UTF16PtrFromString("open")
		file, err := windows.UTF16PtrFromString(launchPath)
		if err != nil {
			return err
		}
		return windows.ShellExecute(0, verb, file, nil, nil, windows.SW_SHOWNORMAL)
	}

	cmd := exec.Command(launchPath, "--updated")
	return cmd.Start()
}
