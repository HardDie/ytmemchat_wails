//go:build !nomain

package configuration

import (
	"fmt"
	"os/exec"
	"runtime"
)

// openFolder shows dir in Finder, Explorer, or the xdg-open handler.
// It starts the tool and returns without waiting for it.
func openFolder(dir string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", dir)
	case "windows":
		cmd = exec.Command("explorer", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("open folder: %w", err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
