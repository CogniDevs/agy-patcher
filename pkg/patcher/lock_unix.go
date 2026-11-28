//go:build !windows

package patcher

// IsImageLocked is a no-op on non-Windows platforms where running executables can be atomically replaced.
func IsImageLocked(path string) bool {
	return false
}

// AntigravityUpdaterDirs returns nil on non-Windows platforms.
func AntigravityUpdaterDirs() []string {
	return nil
}

// IsUpdaterBusy returns false on non-Windows platforms.
func IsUpdaterBusy(dirs []string) (bool, error) {
	return false, nil
}
