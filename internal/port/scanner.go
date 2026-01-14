package port

import (
	"bytes"
	"os/exec"
	"strings"
)

type Process struct {
	PID     string
	Name    string
	Command string
}

// macOS / Linux implementation using lsof
func FindProcess(port string) ([]Process, error) {
	cmd := exec.Command("lsof", "-nP", "-i", ":"+port)
	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		return []Process{}, nil
	}

	lines := strings.Split(out.String(), "\n")
	var processes []Process

	for i, line := range lines {
		if i == 0 || strings.TrimSpace(line) == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 9 {
			continue
		}

		processes = append(processes, Process{
			Name:    fields[0],
			PID:     fields[1],
			Command: strings.Join(fields[8:], " "),
		})
	}

	return processes, nil
}

func KillProcess(pid string) error {
	cmd := exec.Command("kill", "-9", pid)
	return cmd.Run()
}

