package yes24

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/librarios/librarios-go/internal/pkg/model"
)

type ErrMsg struct {
	err error
}

func (e ErrMsg) Error() string {
	return e.err.Error()
}

type GetBookInfoMsg struct {
	Info *model.BookInfo
}

func GetBookInfoCmd(id string) tea.Cmd {
	return func() tea.Msg {
		info, err := GetBookInfo(id)
		if err != nil {
			return ErrMsg{err}
		}
		return GetBookInfoMsg{Info: info}
	}
}

type WriteBookInfoMsg struct{}

func WriteBookInfoCmd(info *model.BookInfo, basename string) tea.Cmd {
	bookInfoFilename := fmt.Sprintf("%s.txt", basename)
	return func() tea.Msg {
		if err := WriteBookInfo(info, bookInfoFilename); err != nil {
			return ErrMsg{err}
		} else {
			return WriteBookInfoMsg{}
		}
	}
}

type DownloadFinishedMsg struct{}

func DownloadPreviewCmd(id string, basename string) tea.Cmd {
	return func() tea.Msg {
		listener := func(filename string, total, downloaded int) {}
		if err := DownloadPreviewImages(id, basename, listener); err != nil {
			return ErrMsg{err}
		} else {
			return DownloadFinishedMsg{}
		}
	}
}
