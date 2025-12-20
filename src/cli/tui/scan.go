package tui

import (
	"fmt"
	"os"
	"os/exec"
)

// RunScanTUI launches the CLI scan with defaults to simulate TUI until real UI is built.
func RunScanTUI() error {
	cmd := exec.Command(os.Args[0], "scan", "--root", ".", "--output", "table")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	fmt.Println("Launching scan TUI (shim over CLI)")
	return cmd.Run()
}
