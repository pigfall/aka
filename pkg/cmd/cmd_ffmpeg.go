package cmd

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

type CompressAviToMp4Cmd struct {
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
}

// compressAviToMp4Output returns the output path derived from the input path
// when no explicit output is given.
func compressAviToMp4Output(input string) string {
	ext := filepath.Ext(input)
	return strings.TrimSuffix(input, ext) + ".mp4"
}

func (c *CompressAviToMp4Cmd) Run(cmd *cobra.Command, args []string) error {
	input := args[0]
	output := compressAviToMp4Output(input)
	if len(args) == 2 {
		output = args[1]
	}

	if _, err := os.Stat(input); err != nil {
		return fmt.Errorf("input file error: %w", err)
	}

	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return fmt.Errorf("ffmpeg not found in PATH, please install ffmpeg first: %w", err)
	}

	ffmpegCmd := exec.Command(
		"ffmpeg",
		"-i", input,
		"-c:v", "libx264",
		"-crf", "24",
		"-preset", "medium",
		"-vf", "scale=-2:720",
		"-r", "30",
		"-c:a", "aac",
		"-b:a", "128k",
		output,
	)
	ffmpegCmd.Stdin = c.Stdin
	if ffmpegCmd.Stdin == nil {
		ffmpegCmd.Stdin = os.Stdin
	}
	ffmpegCmd.Stdout = c.Stdout
	if ffmpegCmd.Stdout == nil {
		ffmpegCmd.Stdout = os.Stdout
	}
	ffmpegCmd.Stderr = c.Stderr
	if ffmpegCmd.Stderr == nil {
		ffmpegCmd.Stderr = os.Stderr
	}

	if err := ffmpegCmd.Run(); err != nil {
		return fmt.Errorf("ffmpeg compress avi to mp4 error: %w", err)
	}

	fmt.Fprintf(ffmpegCmd.Stderr, "compressed %s to %s\n", input, output)

	return nil
}
