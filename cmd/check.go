package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"portguard/internal/port"

	"github.com/spf13/cobra"
)

var kill bool

func init() {
	rootCmd.Flags().BoolVar(&kill, "kill", false, "Kill the process using the port")
}

func runCheck(cmd *cobra.Command, args []string) error {
	portNumber := args[0]

	if _, err := strconv.Atoi(portNumber); err != nil {
		return fmt.Errorf("invalid port: %s", portNumber)
	}

	processes, err := port.FindProcess(portNumber)
	if err != nil {
		return err
	}

	if len(processes) == 0 {
		fmt.Printf("✅ Port %s is free\n", portNumber)
		return nil
	}

	fmt.Printf("⚠️  Port %s is in use:\n\n", portNumber)

	for _, p := range processes {
		fmt.Printf("PID: %s\nProcess: %s\nCommand: %s\n\n", p.PID, p.Name, p.Command)
	}

	if kill {
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("Are you sure you want to kill these processes? (y/N): ")
		input, _ := reader.ReadString('\n')

		if strings.TrimSpace(strings.ToLower(input)) != "y" {
			fmt.Println("Aborted.")
			return nil
		}

		for _, p := range processes {
			if err := port.KillProcess(p.PID); err != nil {
				fmt.Printf("Failed to kill PID %s: %v\n", p.PID, err)
			} else {
				fmt.Printf("✅ Killed PID %s\n", p.PID)
			}
		}
	}

	return nil
}

