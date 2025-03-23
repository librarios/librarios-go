package cmd

import (
	"fmt"
	"github.com/librarios/librarios-go/internal/pkg/slogx"
	"log/slog"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "importer",
	Short: "importer imports book informations",
}

func init() {
	rootCmd.AddCommand(newScanCmd())
	rootCmd.AddCommand(newVersionCmd())
}

func Execute() {
	logLevel := slogx.GetLogLevelFromEnv("LOG_LEVEL")
	logger := slogx.NewTextLogger(logLevel)
	slog.SetDefault(logger)

	if err := rootCmd.Execute(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
