package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/librarios/librarios-go/internal/app/yes24"
	"github.com/librarios/librarios-go/internal/pkg/model"
)

type CmdArgs struct {
	id      string
	author  bool
	preview bool
}

func parseArgs() CmdArgs {
	author := flag.Bool("author", false, "insert author to filename")
	preview := flag.Bool("preview", true, "download preview images")

	flag.Parse()

	args := flag.Args()

	if len(args) == 0 {
		slog.Error("goods id is not set")
		os.Exit(1)
	}

	return CmdArgs{
		id:      args[0],
		author:  *author,
		preview: *preview,
	}
}

func createFilename(bookInfo *model.BookInfo, cmdArgs CmdArgs) string {
	if cmdArgs.author {
		author := strings.Join(bookInfo.Authors, ",")
		return yes24.NormalizeFilename(
			fmt.Sprintf("%s - %s (%s)", author, bookInfo.Title, bookInfo.GetPublishedYear()),
		)
	} else {
		return yes24.NormalizeFilename(
			fmt.Sprintf("%s (%s)", bookInfo.Title, bookInfo.GetPublishedYear()),
		)
	}
}

func main() {
	args := parseArgs()

	info, err := yes24.GetBookInfo(args.id)
	if err != nil {
		slog.Error("failed to get book info", "id", args.id, "error", err.Error())
		os.Exit(1)
	}

	basename := createFilename(info, args)

	bookInfoFilename := fmt.Sprintf("%s.txt", basename)
	if err := yes24.WriteBookInfo(info, bookInfoFilename); err != nil {
		slog.Error("failed to write book info", "id", args.id, "error", err.Error())
		os.Exit(1)
	}

	if args.preview {
		if err := yes24.DownloadPreviewImages(args.id, basename); err != nil {
			slog.Error("failed to download preview images", "error", err.Error())
			os.Exit(1)
		}
	}
}
