package cmd

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

type FilesizeCmd struct {
	Out io.Writer
}

// dirSize returns the total size in bytes of all regular files under root.
func dirSize(root string) (int64, error) {
	var total int64
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type().IsRegular() {
			info, err := d.Info()
			if err != nil {
				return err
			}
			total += info.Size()
		}
		return nil
	})
	return total, err
}

// pathSize returns the size in bytes of a file, or the recursive total of a
// directory.
func pathSize(path string) (int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	if info.IsDir() {
		return dirSize(path)
	}
	return info.Size(), nil
}

func (c *FilesizeCmd) Run(cmd *cobra.Command, args []string) error {
	out := c.Out
	if out == nil {
		out = os.Stdout
	}
	for _, p := range args {
		size, err := pathSize(p)
		if err != nil {
			return err
		}
		if len(args) == 1 {
			fmt.Fprintln(out, humanSize(size))
		} else {
			fmt.Fprintf(out, "%s\t%s\n", humanSize(size), p)
		}
	}
	return nil
}
