//go:build windows

package finder

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

func KillPort(port int) error {
	cmd := exec.Command("netstat", "-ano")
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to run netstat: %v", err)
	}

	lines := strings.Split(string(out), "\n")
	for _, line := range lines {
		// Look for lines matching our port and LISTENING state
		if strings.Contains(line, fmt.Sprintf(":%d", port)) && strings.Contains(line, "LISTENING") {
			fields := strings.Fields(line)
			if len(fields) > 0 {
				pidStr := fields[len(fields)-1]
				pid, _ := strconv.Atoi(pidStr)
				if pid > 0 {
					killCmd := exec.Command("taskkill", "/PID", pidStr, "/F")
					if err := killCmd.Run(); err != nil {
						return fmt.Errorf("failed to kill PID %d: %v", pid, err)
					}
					fmt.Printf("✅ Killed process with PID %d on port %d\n", pid, port)
					return nil
				}
			}
		}
	}
	return fmt.Errorf("no process found listening on port %d", port)
}

func ListPorts() {
	fmt.Println("Active ports on Windows (netstat --list not fully implemented)")
}
