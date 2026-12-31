package mame

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

func mameWorkingDir(command string) string {
	if runtime.GOOS != "windows" {
		return ""
	}
	path, err := exec.LookPath(command)
	if err != nil {
		return ""
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return ""
	}
	return filepath.Dir(path)
}

func mameRelativeRoot(command string) (string, error) {
	if dir := mameWorkingDir(command); dir != "" {
		return dir, nil
	}
	return os.Getwd()
}

func mameProcess(ctx context.Context, command string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, command, args...)
	cmd.Dir = mameWorkingDir(command)
	if runtime.GOOS == "windows" && cmd.Err == nil {
		if abs, err := filepath.Abs(cmd.Path); err == nil {
			cmd.Path = abs
		}
	}
	configureMAMEProcess(cmd)
	return cmd
}

func detectCatVerForMAME(explicit, command string) string {
	if explicit != "" {
		// Explicit configuration must not silently disappear behind autodetection.
		// loadCategoryMetadata reports an invalid path and uses bundled metadata.
		return explicit
	}
	if dir := mameWorkingDir(command); dir != "" {
		for _, path := range []string{filepath.Join(dir, "catver.ini"), filepath.Join(dir, "folders", "catver.ini")} {
			if st, err := os.Stat(path); err == nil && !st.IsDir() {
				return path
			}
		}
	}
	return detectCatVer(explicit)
}
