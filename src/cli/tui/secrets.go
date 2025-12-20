package tui

import (
	"fmt"
	"os"
	"os/exec"
)

// RunSecretsTUI launches the CLI secrets commands to simulate a TUI list.
func RunSecretsTUI() error {
	cmd := exec.Command(os.Args[0], "vaults")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	fmt.Println("Launching secrets TUI (shim over CLI)")
	return cmd.Run()
}
