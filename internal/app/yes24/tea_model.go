package yes24

import (
	"fmt"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/librarios/librarios-go/internal/pkg/model"
)

const (
	statusInput             = 0
	statusFetching          = 1
	statusSelectingFilename = 2
	statusDownloading       = 3
)

var docStyle = lipgloss.NewStyle().Margin(1, 2)

type FilenameItem struct {
	filename string
}

func (i FilenameItem) Title() string {
	return i.filename
}

func (i FilenameItem) Description() string {
	return ""
}

func (i FilenameItem) FilterValue() string {
	return i.filename
}

type Model struct {
	idInput      textinput.Model
	filenameList list.Model

	bookInfo *model.BookInfo
	basename string
	goodsID  string

	status int
	err    error
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	// window resize
	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()
		m.filenameList.SetSize(msg.Width-h, msg.Height-v)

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
				m.basename = m.filenameList.SelectedItem().FilterValue()
				m.status = statusDownloading
				return m, WriteBookInfoCmd(m.bookInfo, m.basename)
			}
		}

	// fetched bookInfo
	case GetBookInfoMsg:
		m.bookInfo = msg.Info
		m.filenameList.SetItems([]list.Item{
			FilenameItem{filename: CreateFilename(msg.Info, false)},
			FilenameItem{filename: CreateFilename(msg.Info, true)},
		})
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
	if m.status == statusInput {
		m.idInput, cmd = m.idInput.Update(msg)
		return m, cmd
	}
	if m.status == statusSelectingFilename {
		m.filenameList, cmd = m.filenameList.Update(msg)
		return m, cmd
	}
	return m, nil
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
		return docStyle.Render(m.filenameList.View())

	case statusDownloading:
		return "Downloading..."
	}

	return ""
}

func InitialModel() Model {
	ti := textinput.New()
	ti.Focus()
	ti.Width = 100

	l := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	d := list.NewDefaultDelegate()
	d.SetSpacing(0)
	d.ShowDescription = false
	l.SetDelegate(d)
	l.Title = "Select filename to create:"

	return Model{
		idInput:      ti,
		filenameList: l,
		status:       statusInput,
	}
}
