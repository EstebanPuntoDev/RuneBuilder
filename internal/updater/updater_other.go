//go:build !windows

package updater

import "os/exec"

func LaunchUpdatedProcess(launchPath string, isInstaller bool) error {
	if isInstaller {
		return exec.Command(launchPath).Start()
	}
	return exec.Command(launchPath, "--updated").Start()
}
