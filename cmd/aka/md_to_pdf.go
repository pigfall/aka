package main

import (
	pkgcmd "github.com/pigfall/aka/pkg/cmd"
	"github.com/spf13/cobra"
)

func mdToPdfCmd() *cobra.Command {
	c := &cobra.Command{
		Use: "md-to-pdf",
	}

	install := pkgcmd.MdToPdfInstallCmd{}
	installCmd := &cobra.Command{
		Use:   "install",
		Short: "Install md-to-pdf globally by npm",
		Args:  cobra.NoArgs,
		RunE:  install.Run,
	}

	c.AddCommand(installCmd)

	return c
}
