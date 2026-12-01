package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"github.com/spf13/cobra"
)

const mdToPdfRegistry = "https://registry.npmmirror.com"

type MdToPdfInstallCmd struct {
}

func (c *MdToPdfInstallCmd) Run(cmd *cobra.Command, args []string) error {
	npmCommand := "npm"
	if runtime.GOOS == "windows" {
		npmCommand = "npm.cmd"
	}

	if _, err := exec.LookPath(npmCommand); err != nil {
		return fmt.Errorf("npm not found, please install nodejs first: %w", err)
	}

	installCmd := exec.Command(
		npmCommand,
		"install",
		"--global",
		"md-to-pdf",
		fmt.Sprintf("--registry=%s", mdToPdfRegistry),
	)
	installCmd.Stdin = os.Stdin
	installCmd.Stdout = os.Stdout
	installCmd.Stderr = os.Stderr

	if err := installCmd.Run(); err != nil {
		return fmt.Errorf("install md-to-pdf by npm error: %w", err)
	}

	fmt.Fprintln(os.Stderr, "md-to-pdf installed successfully")

	return nil
}
