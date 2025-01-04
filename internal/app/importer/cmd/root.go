package cmd

import (
	"fmt"
	"github.com/librarios/librarios-go/internal/pkg/xlog"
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
	logLevel := xlog.GetLogLevelFromEnv("LOG_LEVEL")
	logger := xlog.NewTextLogger(logLevel)
	slog.SetDefault(logger)

	if err := rootCmd.Execute(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
