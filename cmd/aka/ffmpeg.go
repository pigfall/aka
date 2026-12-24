package main

import (
	pkgcmd "github.com/pigfall/aka/pkg/cmd"
	"github.com/spf13/cobra"
)

func ffmpegCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "ffmpeg",
		Short: "ffmpeg helper commands",
	}

	compressAviToMp4 := pkgcmd.CompressAviToMp4Cmd{}
	compressAviToMp4Cmd := &cobra.Command{
		Use:   "compress-avi-to-mp4 INPUT [OUTPUT]",
		Short: "Compress an avi file into a 720p mp4 using ffmpeg",
		Args:  cobra.RangeArgs(1, 2),
		RunE:  compressAviToMp4.Run,
	}

	c.AddCommand(compressAviToMp4Cmd)

	return c
}
