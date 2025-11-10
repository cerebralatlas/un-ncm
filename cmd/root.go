// Package cmd provides the command-line interface for the un-ncm tool.
// It uses the Cobra library to define commands and handle CLI interactions.
package cmd

import (
	"fmt"
	"os"
	"un-ncm/ncm"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "un-ncm [file.ncm ...]",
	Short: "Decrypt NetEase Cloud Music (NCM) encrypted files",
	Long: `un-ncm is a command-line tool to decrypt NCM files to standard audio formats.

NCM is a proprietary encrypted audio format used by NetEase Cloud Music.
This tool converts NCM files back to their original format (MP3, FLAC, etc.).

Examples:
  un-ncm song.ncm                    # Decrypt a single file
  un-ncm song1.ncm song2.ncm         # Decrypt multiple files
  un-ncm /path/to/music/*.ncm        # Decrypt all NCM files in a directory`,
	Run: func(cmd *cobra.Command, args []string) {
		// Show help if no files provided
		if len(args) == 0 {
			cmd.Help()
			return
		}

		// Process each file
		successCount := 0
		for _, filePath := range args {
			fmt.Printf("Decoding: %s\n", filePath)
			if err := ncm.Decode(filePath); err != nil {
				fmt.Fprintf(os.Stderr, "Error decoding %s: %v\n", filePath, err)
			} else {
				successCount++
			}
		}

		// Summary
		if len(args) > 1 {
			fmt.Printf("\nSuccessfully decoded %d/%d files\n", successCount, len(args))
		}
	},
}

// Execute runs the root command and handles any errors.
// This is called by main.main() and is the entry point for the CLI.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
