package screens

import (
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/yfernandes/yamlang/internal/config"
)

// eventListItem represents a single event in the flat list for navigation
type eventListItem struct {
	monthStr string
	eventID  string
	event    *config.Event
}

type EventsScreen struct {
	config       *config.Config
	items        []eventListItem // flat list of all events
	cursor       int             // position in items
	scrollOffset int             // first visible item index
	width        int
	height       int
}

func NewEventsScreen(cfg *config.Config, width, height int) *EventsScreen {
	items := buildEventItems(cfg)

	return &EventsScreen{
		config: cfg,
		items:  items,
		cursor: 0,
		width:  width,
		height: height,
	}
}

// buildEventItems creates a flat list of events from config, grouped by month
func buildEventItems(cfg *config.Config) []eventListItem {
	var items []eventListItem

	// Group events by month
	eventsByMonth := make(map[string][]struct {
		id    string
		event *config.Event
	})

	for id, event := range cfg.Events {
		eventsByMonth[event.Month] = append(eventsByMonth[event.Month], struct {
			id    string
			event *config.Event
		}{id, &event})
	}

	// Sort months
	var months []string
	for month := range eventsByMonth {
		months = append(months, month)
	}
	sort.Strings(months)

	// Build flat list with proper ordering
	for _, month := range months {
		events := eventsByMonth[month]
		// Sort events within month by ID for consistency
		sort.Slice(events, func(i, j int) bool {
			return events[i].id < events[j].id
		})

		for _, e := range events {
			items = append(items, eventListItem{
				monthStr: month,
				eventID:  e.id,
				event:    e.event,
			})
		}
	}

	return items
}

func (s *EventsScreen) Init() tea.Cmd {
	return nil
}

func (s *EventsScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "j", "down":
			if s.cursor < len(s.items)-1 {
				s.cursor++
				s.updateScroll()
			}
		case "k", "up":
			if s.cursor > 0 {
				s.cursor--
				s.updateScroll()
			}
		}
	}
	return s, nil
}

// updateScroll adjusts scrollOffset to keep cursor in optimal position
func (s *EventsScreen) updateScroll() {
	// Calculate available height for list items
	// Height - padding (2) - title (1) - empty line (1) - hints (1) = height - 5
	availableHeight := s.height - 5
	if availableHeight < 1 {
		return // Not enough space, don't scroll
	}

	// Position of cursor relative to scroll offset
	cursorOnScreen := s.cursor - s.scrollOffset

	// Calculate thirds
	topThird := availableHeight / 3
	bottomThird := (availableHeight * 2) / 3

	// Scroll up if cursor is in upper third
	if cursorOnScreen < topThird && s.scrollOffset > 0 {
		s.scrollOffset = s.cursor - topThird
		if s.scrollOffset < 0 {
			s.scrollOffset = 0
		}
	}

	// Scroll down if cursor is in lower third
	if cursorOnScreen > bottomThird {
		s.scrollOffset = s.cursor - bottomThird
		maxScroll := len(s.items) - availableHeight
		if s.scrollOffset > maxScroll {
			s.scrollOffset = maxScroll
		}
		if s.scrollOffset < 0 {
			s.scrollOffset = 0
		}
	}
}

func (s *EventsScreen) View() string {
	baseStyle := lipgloss.NewStyle().
		Padding(1, 2)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#89dceb")).
		MarginBottom(1)

	hintsStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6c7086")).
		MarginTop(1)

	title := titleStyle.Render("📅 Events")
	hints := hintsStyle.Render("a: add | e: edit | d: delete | j/k: navigate | Esc: back")

	listContent := s.renderEventsList()

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		listContent,
		"",
		hints,
	)

	return baseStyle.Render(content)
}

// renderEventsList renders the nested list of events grouped by month
func (s *EventsScreen) renderEventsList() string {
	if len(s.items) == 0 {
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6c7086")).
			Render("No events configured")
	}

	// Calculate available height for list items
	availableHeight := s.height - 5
	if availableHeight < 1 {
		availableHeight = 1
	}

	var lines []string
	var currentMonth string
	lineCount := 0

	// Render only visible items based on scrollOffset
	endIdx := s.scrollOffset + availableHeight
	if endIdx > len(s.items) {
		endIdx = len(s.items)
	}

	for i := s.scrollOffset; i < endIdx; i++ {
		item := s.items[i]

		// Render month header if it changed
		if item.monthStr != currentMonth {
			currentMonth = item.monthStr

			monthStyle := lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#a6e3a1"))

			lines = append(lines, monthStyle.Render(currentMonth))
			lineCount++
		}

		// Render event item
		isSelected := i == s.cursor
		eventLine := s.renderEventItem(item, isSelected)
		lines = append(lines, eventLine)
		lineCount++
	}

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

// renderEventItem renders a single event with proper indentation and selection highlight
func (s *EventsScreen) renderEventItem(item eventListItem, selected bool) string {
	prefix := "  └─ "

	eventStyle := lipgloss.NewStyle()

	if selected {
		eventStyle = eventStyle.
			Foreground(lipgloss.Color("#cdd6f4")).
			Background(lipgloss.Color("#45475a")).
			Bold(true).
			Padding(0, 1)
	} else {
		eventStyle = eventStyle.
			Foreground(lipgloss.Color("#cdd6f4"))
	}

	// Format: "ID: Label [tags...]"
	var sb strings.Builder
	sb.WriteString(item.eventID)
	sb.WriteString(": ")
	sb.WriteString(item.event.Label)

	if len(item.event.Tags) > 0 {
		sb.WriteString(" [")
		for j, tag := range item.event.Tags {
			if j > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(tag)
		}
		sb.WriteString("]")
	}

	return prefix + eventStyle.Render(sb.String())
}

func (s *EventsScreen) SetSize(width, height int) {
	s.width = width
	s.height = height
}

func (s *EventsScreen) GetSelectedID() string {
	if s.cursor < 0 || s.cursor >= len(s.items) {
		return ""
	}
	return s.items[s.cursor].eventID
}

func (s *EventsScreen) UpdateData(cfg *config.Config) {
	s.config = cfg
	s.items = buildEventItems(cfg)
	// Clamp cursor to valid range
	if s.cursor >= len(s.items) {
		s.cursor = len(s.items) - 1
	}
	if s.cursor < 0 {
		s.cursor = 0
	}
}
