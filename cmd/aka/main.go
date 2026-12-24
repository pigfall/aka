package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	cmd := cobra.Command{
		Use: "aka",
	}

	cmd.AddCommand(
		k3sCmd(),
		k8sCmd(),
		nvimCmd(),
		nvmCmd(),
		playwrightCmd(),
		personalizeCmd(),
		nodejsCmd(),
		cipherCmd(),
		tlstunCmd(),
		ripgrepCmd(),
		reactCmd(),
		dlvCmd(),
		dockerCmd(),
		kubectlCmd(),
		ghCmd(),
		opencodeCmd(),
		csCmd(),
		mdToPdfCmd(),
		filesizeCmd(),
		ffmpegCmd(),
	)

	cmd.SilenceUsage = true

	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
