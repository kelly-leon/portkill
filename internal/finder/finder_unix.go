//go:build !windows

package finder

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

func KillPort(port int) error {
	cmd := exec.Command("lsof", "-i", fmt.Sprintf(":%d", port), "-t")
	out, err := cmd.Output()
	if err != nil || len(strings.TrimSpace(string(out))) == 0 {
		return fmt.Errorf("no process found listening on port %d", port)
	}

	pidStr := strings.TrimSpace(string(out))
	pid, _ := strconv.Atoi(pidStr)
	
	killCmd := exec.Command("kill", "-9", pidStr)
	if err := killCmd.Run(); err != nil {
		return fmt.Errorf("failed to kill PID %d: %v", pid, err)
	}
	
	fmt.Printf("✅ Killed process with PID %d on port %d\n", pid, port)
	return nil
}

func ListPorts() {
	fmt.Println("Active ports on Unix (lsof --list not fully implemented)")
}
