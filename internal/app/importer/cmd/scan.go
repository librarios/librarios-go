package cmd

import (
	"context"
	"github.com/librarios/librarios-go/internal/app/importer/scan"
	"github.com/spf13/cobra"
	"log/slog"
	"os"
)

func newScanCmd() *cobra.Command {
	var output string
	var scanCmd = &cobra.Command{
		Use:   "scan [directory to scan]",
		Short: "Scan directories to read book information",
		Args:  cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			directory := args[0]
			runScan(directory, output)
		},
	}

	scanCmd.Flags().StringVarP(&output, "output", "o", "", "Output .ndjson file to export")
	return scanCmd
}

func runScan(directory string, output string) {
	scanInfoList, err := scan.ProcessDir(context.Background(), directory)
	if err != nil {
		slog.Error("failed to scan info files", "directory", directory, "error", err)
		os.Exit(1)
	}

	if len(output) > 0 {
		if err = scan.WriteScanInfoListToFile(output, scanInfoList); err != nil {
			slog.Error("failed to export scan info", "output", output, "error", err)
			os.Exit(1)
		}
	} else {
		if err = scan.PrintScanInfoList(scanInfoList); err != nil {
			slog.Error("failed to print scan info", "error", err)
			os.Exit(1)
		}
	}
}
