package main

import (
	pkgcmd "github.com/pigfall/aka/pkg/cmd"
	"github.com/spf13/cobra"
)

func filesizeCmd() *cobra.Command {
	c := pkgcmd.FilesizeCmd{}
	return &cobra.Command{
		Use:   "filesize PATH...",
		Short: "Show the size of a file or directory",
		Args:  cobra.MinimumNArgs(1),
		RunE:  c.Run,
	}
}
