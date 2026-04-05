package printer

import (
	"fmt"
	"os/exec"
)

// CUPSPrinter handles local printers via macOS CUPS (lp command).
type CUPSPrinter struct {
	printerName string
}

// NewCUPSPrinter creates a new printer using the CUPS system name.
func NewCUPSPrinter(printerName string) (*CUPSPrinter, error) {
	return &CUPSPrinter{printerName: printerName}, nil
}

func (c *CUPSPrinter) Write(p []byte) (int, error) {
	// Execute the lp command to send raw data
	// -d specifies the printer name, -o raw specifies to send raw data
	cmd := exec.Command("lp", "-d", c.printerName, "-o", "raw")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return 0, fmt.Errorf("failed to open stdin pipe: %v", err)
	}

	go func() {
		defer stdin.Close()
		stdin.Write(p)
	}()

	if err := cmd.Run(); err != nil {
		return 0, fmt.Errorf("failed to execute lp command: %v", err)
	}

	return len(p), nil
}

func (c *CUPSPrinter) Close() error {
	return nil
}
