//go:build windows

package patcher

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

const procQueryLimitedInfo = 0x1000

var (
	kernel32                   = syscall.NewLazyDLL("kernel32.dll")
	procQueryFullProcessImageW = kernel32.NewProc("QueryFullProcessImageNameW")
)

// IsImageLocked probes whether a Windows process currently holds path open for execution or exclusive access.
func IsImageLocked(path string) bool {
	if path == "" {
		return false
	}
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err == nil {
		_ = f.Close()
		return false
	}
	var errno syscall.Errno
	if errors.As(err, &errno) {
		return errno == 5 || errno == 32 || errno == 33 // ACCESS_DENIED, SHARING_VIOLATION, LOCK_VIOLATION
	}
	return false
}

// AntigravityUpdaterDirs returns pending updater directories under %LOCALAPPDATA%\*antigravity*-updater\pending.
func AntigravityUpdaterDirs() []string {
	base := strings.TrimSpace(os.Getenv("LOCALAPPDATA"))
	if base == "" {
		return nil
	}
	entries, err := os.ReadDir(base)
	if err != nil {
		return nil
	}
	var dirs []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		lower := strings.ToLower(entry.Name())
		if strings.Contains(lower, "antigravity") && strings.HasSuffix(lower, "-updater") {
			dirs = append(dirs, filepath.Join(base, entry.Name(), "pending"))
		}
	}
	return dirs
}

// IsUpdaterBusy reports whether a staged Antigravity NSIS/electron-updater installer executable is currently running.
func IsUpdaterBusy(dirs []string) (bool, error) {
	installers, err := collectUpdaterInstallers(dirs)
	if err != nil || len(installers) == 0 {
		return false, err
	}

	snap, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false, err
	}
	defer syscall.CloseHandle(snap)

	var pe syscall.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	if err := syscall.Process32First(snap, &pe); err != nil {
		return false, err
	}

	byBase := make(map[string][]string, len(installers))
	for _, inst := range installers {
		clean := filepath.Clean(inst)
		base := strings.ToLower(filepath.Base(clean))
		byBase[base] = append(byBase[base], clean)
	}

	pathBuf := make([]uint16, 1024)
	for {
		exeName := strings.ToLower(syscall.UTF16ToString(pe.ExeFile[:]))
		if candidates := byBase[exeName]; len(candidates) > 0 && pe.ProcessID != 0 {
			if imgPath, ok := queryProcessImagePath(pe.ProcessID, pathBuf); ok {
				for _, cand := range candidates {
					if strings.EqualFold(imgPath, cand) {
						return true, nil
					}
				}
			}
		}
		if err := syscall.Process32Next(snap, &pe); err != nil {
			break
		}
	}
	return false, nil
}

func collectUpdaterInstallers(dirs []string) ([]string, error) {
	var installers []string
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		cached := filepath.Join(filepath.Dir(dir), "installer.exe")
		if info, err := os.Stat(cached); err == nil && !info.IsDir() {
			installers = append(installers, cached)
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			if strings.EqualFold(filepath.Ext(entry.Name()), ".exe") {
				installers = append(installers, filepath.Join(dir, entry.Name()))
			}
		}
	}
	return installers, nil
}

func queryProcessImagePath(pid uint32, pathBuf []uint16) (string, bool) {
	h, err := syscall.OpenProcess(procQueryLimitedInfo, false, pid)
	if err != nil {
		return "", false
	}
	defer syscall.CloseHandle(h)

	n := uint32(len(pathBuf))
	r1, _, _ := procQueryFullProcessImageW.Call(
		uintptr(h),
		0,
		uintptr(unsafe.Pointer(&pathBuf[0])),
		uintptr(unsafe.Pointer(&n)),
	)
	if r1 == 0 || n == 0 {
		return "", false
	}
	return filepath.Clean(syscall.UTF16ToString(pathBuf[:n])), true
}
