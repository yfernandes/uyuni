package components

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type SearchBar struct {
	textInput textinput.Model
	active    bool
}

func NewSearchBar() SearchBar {
	ti := textinput.New()
	ti.Placeholder = "Search..."
	ti.CharLimit = 50
	ti.Width = 30
	ti.Prompt = "🔍 "

	return SearchBar{
		textInput: ti,
		active:    false,
	}
}

func (s SearchBar) Init() tea.Cmd {
	return textinput.Blink
}

func (s SearchBar) Update(msg tea.Msg) (SearchBar, tea.Cmd) {
	var cmd tea.Cmd
	s.textInput, cmd = s.textInput.Update(msg)
	return s, cmd
}

func (s SearchBar) View() string {
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#cba6f7")). // Catppuccin Mauve
		Padding(0, 1).
		Render(s.textInput.View())
}

func (s *SearchBar) SetActive(active bool) {
	s.active = active
	if active {
		s.textInput.Focus()
		s.textInput.SetValue("")
	} else {
		s.textInput.Blur()
		s.textInput.SetValue("")
	}
}

func (s SearchBar) IsActive() bool {
	return s.active
}

func (s SearchBar) Value() string {
	return s.textInput.Value()
}

func (s *SearchBar) SetValue(val string) {
	s.textInput.SetValue(val)
}
