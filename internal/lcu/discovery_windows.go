//go:build windows

package lcu

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// DiscoverLockfile locates LeagueClientUx.exe via Win32 process snapshot
// (pure Go, zero CGO, zero subprocess spawning) and reads its lockfile.
func DiscoverLockfile() (*LockfileInfo, error) {
	if dir, ok := findLeagueInstallDirByProcess(); ok {
		if info, err := readLockfile(filepath.Join(dir, "lockfile"), dir); err == nil {
			return info, nil
		}
	}

	// Fallback to common Riot installation paths across common drives
	commonPaths := []string{
		`C:\Riot Games\League of Legends`,
		`D:\Riot Games\League of Legends`,
		`E:\Riot Games\League of Legends`,
		`F:\Riot Games\League of Legends`,
		`C:\Program Files\Riot Games\League of Legends`,
		`D:\Games\Riot Games\League of Legends`,
	}
	for _, dir := range commonPaths {
		if info, err := readLockfile(filepath.Join(dir, "lockfile"), dir); err == nil {
			return info, nil
		}
	}

	return nil, os.ErrNotExist
}

func findLeagueInstallDirByProcess() (string, bool) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return "", false
	}
	defer windows.CloseHandle(snap)

	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))

	if err := windows.Process32First(snap, &entry); err != nil {
		return "", false
	}

	for {
		exeName := windows.UTF16ToString(entry.ExeFile[:])
		if strings.EqualFold(exeName, "LeagueClientUx.exe") || strings.EqualFold(exeName, "LeagueClient.exe") {
			if fullPath, ok := queryProcessPath(entry.ProcessID); ok {
				return filepath.Dir(fullPath), true
			}
		}
		if err := windows.Process32Next(snap, &entry); err != nil {
			break
		}
	}
	return "", false
}

func queryProcessPath(pid uint32) (string, bool) {
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return "", false
	}
	defer windows.CloseHandle(handle)

	buf := make([]uint16, windows.MAX_PATH*2)
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(handle, 0, &buf[0], &size); err != nil {
		return "", false
	}
	return windows.UTF16ToString(buf[:size]), true
}

func readLockfile(lockfilePath, installDir string) (*LockfileInfo, error) {
	raw, err := os.ReadFile(lockfilePath)
	if err != nil {
		return nil, err
	}
	parts := strings.Split(strings.TrimSpace(string(raw)), ":")
	if len(parts) < 5 {
		return nil, fmt.Errorf("lockfile con formato inesperado")
	}
	pid, err := strconv.Atoi(parts[1])
	if err != nil {
		return nil, err
	}
	port, err := strconv.Atoi(parts[2])
	if err != nil {
		return nil, err
	}
	return &LockfileInfo{
		ProcessName: parts[0],
		PID:         pid,
		Port:        port,
		Password:    parts[3],
		Protocol:    parts[4],
		InstallDir:  installDir,
	}, nil
}
