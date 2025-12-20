package tui

import (
	"fmt"
	"os"
	"os/exec"
)

// RunApplyTUI launches the CLI apply with defaults to simulate TUI until real UI is built.
func RunApplyTUI() error {
	cmd := exec.Command(os.Args[0], "apply", "--root", ".", "--dry-run", "--output-json")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	fmt.Println("Launching apply TUI (shim over CLI)")
	return cmd.Run()
}
