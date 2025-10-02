package tui

import (
	"fmt"
	"snip/internal/export"
	"snip/internal/storage"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	appStyle = lipgloss.NewStyle().Padding(1, 2)

	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFDF5")).
			Background(lipgloss.Color("#25A065")).
			Padding(0, 1)

	categoryStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFA500")).
			Bold(true)

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262"))
)

type mode int

const (
	modeList mode = iota
	modeAdd
	modeExport
)

type item struct {
	title       string
	description string
	index       int
}

func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.description }
func (i item) FilterValue() string { return i.title }

type model struct {
	store        *storage.Store
	weekData     *storage.WeekData
	list         list.Model
	textInput    textinput.Model
	viewport     viewport.Model
	mode         mode
	category     string
	width        int
	height       int
	err          error
	message      string
	exportText   string
}

func initialModel() model {
	store := storage.NewStore()
	weekData, _ := store.GetCurrentWeek()

	// Create list items from entries
	items := []list.Item{}
	for i, entry := range weekData.Entries {
		author := ""
		if entry.Author != "" {
			author = fmt.Sprintf(" [%s]", entry.Author)
		}
		items = append(items, item{
			title:       fmt.Sprintf("[%s] %s%s", entry.Category, entry.Text, author),
			description: entry.Timestamp.Format("Mon Jan 2 15:04"),
			index:       i,
		})
	}

	delegate := list.NewDefaultDelegate()
	l := list.New(items, delegate, 0, 0)
	l.Title = fmt.Sprintf("Weekly Snippets - %s %d", weekData.Week, weekData.Year)
	l.AdditionalShortHelpKeys = func() []key.Binding {
		return []key.Binding{
			key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "add")),
			key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "delete")),
			key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "export")),
			key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "refresh")),
		}
	}

	ti := textinput.New()
	ti.Placeholder = "Enter snippet text..."
	ti.Focus()
	ti.Width = 50

	vp := viewport.New(80, 20)
	vp.Style = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#25A065")).
		Padding(1)

	return model{
		store:     store,
		weekData:  weekData,
		list:      l,
		textInput: ti,
		viewport:  vp,
		mode:      modeList,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.list.SetSize(msg.Width-4, msg.Height-4)
		m.viewport.Width = msg.Width - 8
		m.viewport.Height = msg.Height - 12
		return m, nil

	case tea.KeyMsg:
		switch m.mode {
		case modeList:
			switch msg.String() {
			case "q", "ctrl+c":
				return m, tea.Quit
			case "a":
				return m.showAddMenu(), nil
			case "d":
				if len(m.list.Items()) > 0 {
					selected := m.list.SelectedItem()
					if item, ok := selected.(item); ok {
						m.store.DeleteEntry(item.index)
						return m.refresh(), nil
					}
				}
			case "e":
				m.exportText = export.GenerateEmail(m.weekData)
				m.viewport.SetContent(m.exportText)
				m.viewport.GotoTop()
				m.mode = modeExport
				return m, nil
			case "r":
				return m.refresh(), nil
			}

		case modeAdd:
			switch msg.String() {
			case "esc":
				m.mode = modeList
				m.textInput.SetValue("")
				return m, nil
			case "enter":
				text := m.textInput.Value()
				if text != "" {
					err := m.store.AddEntry(m.category, text)
					if err != nil {
						m.err = err
					} else {
						m.message = fmt.Sprintf("Added to %s", m.category)
					}
					m.textInput.SetValue("")
					return m.refresh(), nil
				}
			case "1":
				m.category = "outcomes"
				m.textInput.Focus()
				return m, nil
			case "2":
				m.category = "code"
				m.textInput.Focus()
				return m, nil
			case "3":
				m.category = "project"
				m.textInput.Focus()
				return m, nil
			case "4":
				m.category = "blockers"
				m.textInput.Focus()
				return m, nil
			}

		case modeExport:
			switch msg.String() {
			case "esc", "q":
				m.mode = modeList
				return m, nil
			case "s":
				err := m.store.SaveExport(m.exportText)
				if err != nil {
					m.err = err
				} else {
					m.message = "Export saved!"
					m.mode = modeList
				}
				return m, nil
			}
		}
	}

	var cmd tea.Cmd
	switch m.mode {
	case modeList:
		m.list, cmd = m.list.Update(msg)
	case modeAdd:
		m.textInput, cmd = m.textInput.Update(msg)
	case modeExport:
		m.viewport, cmd = m.viewport.Update(msg)
	}

	return m, cmd
}

func (m model) View() string {
	switch m.mode {
	case modeList:
		msg := ""
		if m.message != "" {
			msg = lipgloss.NewStyle().Foreground(lipgloss.Color("#00FF00")).Render(m.message) + "\n"
		}
		if m.err != nil {
			msg = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF0000")).Render(m.err.Error()) + "\n"
		}
		return appStyle.Render(msg + m.list.View())

	case modeAdd:
		var sb strings.Builder
		sb.WriteString(titleStyle.Render("Add Snippet") + "\n\n")

		if m.category == "" {
			sb.WriteString("Select category:\n\n")
			sb.WriteString("  1. 🎯 Outcomes\n")
			sb.WriteString("  2. 💻 Code\n")
			sb.WriteString("  3. 📋 Project\n")
			sb.WriteString("  4. 🚧 Blockers\n\n")
			sb.WriteString(helpStyle.Render("Press 1-4 to select • ESC to cancel"))
		} else {
			sb.WriteString(fmt.Sprintf("Category: %s\n\n", categoryStyle.Render(m.category)))
			sb.WriteString(m.textInput.View() + "\n\n")
			sb.WriteString(helpStyle.Render("Enter to save • ESC to cancel"))
		}

		return appStyle.Render(sb.String())

	case modeExport:
		var sb strings.Builder
		sb.WriteString(titleStyle.Render("Export Preview") + "\n\n")

		exportStatus := ""
		if m.weekData.Exported {
			exportStatus = " " + lipgloss.NewStyle().Foreground(lipgloss.Color("#00FF00")).Render("✓ Already exported")
		}
		sb.WriteString(fmt.Sprintf("Week %s %d (%s - %s)%s\n\n",
			m.weekData.Week,
			m.weekData.Year,
			m.weekData.StartDate.Format("Jan 2"),
			m.weekData.EndDate.Format("Jan 2"),
			exportStatus,
		))

		sb.WriteString(m.viewport.View() + "\n\n")
		sb.WriteString(helpStyle.Render("s: save export • q/esc: back • ↑/↓: scroll"))

		return appStyle.Render(sb.String())

	default:
		return ""
	}
}

func (m model) showAddMenu() model {
	m.mode = modeAdd
	m.category = ""
	m.message = ""
	m.err = nil
	return m
}

func (m model) refresh() model {
	weekData, _ := m.store.GetCurrentWeek()
	m.weekData = weekData

	items := []list.Item{}
	for i, entry := range weekData.Entries {
		author := ""
		if entry.Author != "" {
			author = fmt.Sprintf(" [%s]", entry.Author)
		}
		items = append(items, item{
			title:       fmt.Sprintf("[%s] %s%s", entry.Category, entry.Text, author),
			description: entry.Timestamp.Format("Mon Jan 2 15:04"),
			index:       i,
		})
	}

	m.list.SetItems(items)
	m.mode = modeList
	return m
}

func Start() error {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	_, err := p.Run()
	return err
}
