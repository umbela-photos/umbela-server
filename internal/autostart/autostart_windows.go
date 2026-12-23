package autostart

import (
	"fmt"
	"os/exec"
	"strings"
	"syscall"
)

func taskName(id string) string { return "umbela-server-" + id }

// schtasks runs without a console, the desktop program has none to share.
func schtasks(args ...string) *exec.Cmd {
	cmd := exec.Command("schtasks", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd
}

// register creates a scheduled task that runs at logon.
func register(id, exe, userFolder string) error {
	command := fmt.Sprintf(`"%s" startup --boot "%s"`, exe, userFolder)
	out, err := schtasks("/Create", "/TN", taskName(id), "/TR", command, "/SC", "ONLOGON", "/F").CombinedOutput()
	if err != nil {
		return fmt.Errorf("schtasks: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func registered(id string) bool {
	return schtasks("/Query", "/TN", taskName(id)).Run() == nil
}

func unregister(id string) error {
	out, err := schtasks("/Delete", "/TN", taskName(id), "/F").CombinedOutput()
	if err != nil {
		return fmt.Errorf("schtasks: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
