package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/librarios/librarios-go/internal/app/yes24"
)

var logger *slog.Logger

type CLIOptions struct {
	id      string
	author  bool
	preview bool
}

func startCLI(opts CLIOptions) {
	// basename defaults to goods ID so preview download can proceed
	// even when book info parsing fails.
	basename := opts.id

	info, err := yes24.GetBookInfo(opts.id)
	if err != nil {
		logger.Error("failed to get book info", "id", opts.id, "error", err.Error())
		// JSON 파싱 등에 실패해도 preview 다운로드는 계속 진행한다.
		// preview를 받지 않는 경우에만 종료한다.
		if !opts.preview {
			os.Exit(1)
		}
	} else {
		basename = yes24.CreateFilename(info, opts.author)

		bookInfoFilename := fmt.Sprintf("%s.txt", basename)
		if err := yes24.WriteBookInfo(info, bookInfoFilename); err != nil {
			logger.Error("failed to write book info", "id", opts.id, "error", err.Error())
			if !opts.preview {
				os.Exit(1)
			}
		}
	}

	if opts.preview {
		listener := func(filename string, total, downloaded int) {
			logger.Info("downloaded", "filename", filename)
		}
		if err := yes24.DownloadPreviewImages(opts.id, basename, listener); err != nil {
			logger.Error("failed to download preview images", "error", err.Error())
			os.Exit(1)
		}
	}
}

func startTUI() {
	p := tea.NewProgram(yes24.InitialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		logger.Error("failed to start TUI", "error", err)
	}
}

func main() {
	logLevel := new(slog.LevelVar)
	logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: logLevel}))
	yes24.SetLogger(logger)

	author := flag.Bool("author", false, "insert author to filename")
	preview := flag.Bool("preview", true, "download preview images")

	flag.Parse()

	args := flag.Args()

	if len(args) == 0 {
		logLevel.Set(slog.LevelError)
		startTUI()
	} else {
		logLevel.Set(slog.LevelInfo)
		startCLI(CLIOptions{
			id:      args[0],
			author:  *author,
			preview: *preview,
		})
	}
}
