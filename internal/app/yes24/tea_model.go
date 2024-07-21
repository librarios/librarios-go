package yes24

import (
	"fmt"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/librarios/librarios-go/internal/pkg/model"
)

const statusInput = 0
const statusFetching = 1
const statusSelectingFilename = 2
const statusDownloading = 3

type Model struct {
	idInput textinput.Model

	bookInfo *model.BookInfo
	basename string
	goodsID  string

	totalPages      int
	downloadedPages int

	candidates []string
	cursor     int
	status     int
	err        error
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	// key pressed
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			return m, tea.Quit

		case "enter":
			if m.status == statusInput {
				m.goodsID = m.idInput.Value()
				m.status = statusFetching
				return m, GetBookInfoCmd(m.goodsID)
			}
			if m.status == statusSelectingFilename {
				m.basename = m.candidates[m.cursor]
				m.status = statusDownloading
				return m, WriteBookInfoCmd(m.bookInfo, m.basename)
			}

		case "up":
			if m.status == statusSelectingFilename {
				if m.cursor > 0 {
					m.cursor--
				}
			}

		case "down":
			if m.status == statusSelectingFilename {
				if m.cursor < len(m.candidates)-1 {
					m.cursor++
				}
			}
		}

	// fetched bookInfo
	case GetBookInfoMsg:
		m.bookInfo = msg.Info
		m.candidates = append(m.candidates,
			CreateFilename(msg.Info, false),
			CreateFilename(msg.Info, true),
		)
		m.status = statusSelectingFilename
		return m, nil

	// wrote bookInfo
	case WriteBookInfoMsg:
		return m, DownloadPreviewCmd(m.goodsID, m.basename)

	// download finished
	case DownloadFinishedMsg:
		return m, tea.Quit

	// on error
	case ErrMsg:
		m.err = msg
		return m, tea.Quit
	}

	var cmd tea.Cmd
	m.idInput, cmd = m.idInput.Update(msg)
	return m, cmd
}

func (m Model) View() string {
	if m.err != nil {
		return fmt.Sprintf("Error: %v\n\n", m.err)
	}

	switch m.status {
	case statusInput:
		return fmt.Sprintf("Enter yes24 goods ID:\n\n%s\n\n%s",
			m.idInput.View(),
			"(esc to quit)")

	case statusFetching:
		return fmt.Sprintf("Fetching %s ...", m.goodsID)

	case statusSelectingFilename:
		lines := "Select filename:\n"
		for i, candidate := range m.candidates {
			cursor := " "
			if m.cursor == i {
				cursor = ">"
			}
			lines += fmt.Sprintf("%s %s\n", cursor, candidate)
		}
		lines += "\n"
		return lines

	case statusDownloading:
		return "Downloading..."
	}

	return ""
}

func InitialModel() Model {
	ti := textinput.New()
	ti.Focus()
	ti.Width = 100

	return Model{
		idInput: ti,
		status:  statusInput,
	}
}
