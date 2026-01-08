package screens

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/formatting"
	"github.com/yfernandes/yamlang/pkg/yamlang"
)

// Color definitions (matching main styles.go)
var (
	colorAffordable   = lipgloss.Color("10") // Green
	colorUnaffordable = lipgloss.Color("9")  // Red
	colorSubtle       = lipgloss.Color("241") // Subtle gray
	colorFocused      = lipgloss.Color("205") // Pink/magenta
)

// PurchasesScreen displays the purchase tree
type PurchasesScreen struct {
	tree         *TreeView
	width        int
	height       int
	scrollOffset int // For scrolling
}

// NewPurchasesScreen creates a new purchases screen with tree view
func NewPurchasesScreen(projection *yamlang.ProjectionResult, width, height int) *PurchasesScreen {
	tree := NewTreeView(projection.ScheduledPurchases)

	return &PurchasesScreen{
		tree:         tree,
		width:        width,
		height:       height,
		scrollOffset: 0,
	}
}

// Init initializes the purchases screen
func (s *PurchasesScreen) Init() tea.Cmd {
	return nil
}

// Update handles purchases screen events
func (s *PurchasesScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "j", "down":
			s.tree.NavigateDown()
			s.updateScroll()
			return s, nil

		case "k", "up":
			s.tree.NavigateUp()
			s.updateScroll()
			return s, nil

		case "l", "right":
			// Expand current folder
			s.tree.ExpandCurrent()
			s.updateScroll()
			return s, nil

		case "h", "left":
			// Collapse current folder
			s.tree.CollapseCurrent()
			s.updateScroll()
			return s, nil

		case "enter", " ":
			// Toggle expansion
			s.tree.toggleExpanded()
			s.updateScroll()
			return s, nil

		case "g":
			// Jump to top
			s.tree.SetSelectedIndex(0)
			s.scrollOffset = 0
			return s, nil

		case "G":
			// Jump to bottom
			visibleNodes := s.tree.GetVisibleNodes()
			if len(visibleNodes) > 0 {
				s.tree.SetSelectedIndex(len(visibleNodes) - 1)
				s.updateScroll()
			}
			return s, nil
		}
	}

	return s, nil
}

// View renders the purchases screen
func (s *PurchasesScreen) View() string {
	visibleNodes := s.tree.GetVisibleNodes()
	selectedIdx := s.tree.GetSelectedIndex()

	// Calculate visible lines
	maxLines := s.height - 4 // Leave room for header/footer
	if maxLines < 1 {
		maxLines = 1
	}

	// Update scroll offset
	if selectedIdx < s.scrollOffset {
		s.scrollOffset = selectedIdx
	} else if selectedIdx >= s.scrollOffset+maxLines {
		s.scrollOffset = selectedIdx - maxLines + 1
	}

	// Render header
	header := lipgloss.NewStyle().
		Bold(true).
		Foreground(colorFocused).
		MarginLeft(2).
		Render("Purchases (Tree View)")

	// Render visible lines
	var lines []string
	for i := s.scrollOffset; i < len(visibleNodes) && i < s.scrollOffset+maxLines; i++ {
		node := visibleNodes[i]
		isSelected := i == selectedIdx

		// Render node
		nodeStr := s.renderNode(node, isSelected)
		lines = append(lines, nodeStr)
	}

	// Render status bar at bottom
	statusText := fmt.Sprintf("%d/%d items", selectedIdx+1, len(visibleNodes))
	statusBar := lipgloss.NewStyle().
		Foreground(colorSubtle).
		Render(statusText)

	// Combine
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		lipgloss.JoinVertical(lipgloss.Left, lines...),
		statusBar,
	)

	return content
}

// SetSize updates the screen dimensions
func (s *PurchasesScreen) SetSize(width, height int) {
	s.width = width
	s.height = height
}

// UpdateData refreshes the purchases with new projection data
func (s *PurchasesScreen) UpdateData(projection *yamlang.ProjectionResult) {
	// Rebuild tree with new data
	s.tree = NewTreeView(projection.ScheduledPurchases)
	s.scrollOffset = 0
}

// GetSelectedPurchase returns the currently selected purchase if it's a leaf node
func (s *PurchasesScreen) GetSelectedPurchase() *yamlang.ScheduledPurchase {
	return s.tree.GetSelectedPurchase()
}

// renderNode renders a tree node with appropriate styling
func (s *PurchasesScreen) renderNode(node *TreeNode, isSelected bool) string {
	// Build indentation
	indent := ""
	for i := 0; i < node.Level; i++ {
		indent += "  "
	}

	// Build icon
	var icon string
	if node.IsFolder {
		if node.Expanded {
			icon = "▼"
		} else {
			icon = "▶"
		}
	} else {
		icon = "●"
	}

	// Build label
	var text string
	if node.IsFolder {
		// Folder node - just the name
		text = fmt.Sprintf("%s%s %s", indent, icon, node.Name)
	} else {
		// Purchase node - add details
		purchase := node.Purchase
		if purchase == nil {
			text = fmt.Sprintf("%s%s %s", indent, icon, node.Name)
		} else {
			// Determine status
			statusIcon := "✗"
			statusColor := colorUnaffordable
			if purchase.ScheduledAt != nil {
				statusIcon = "✓"
				statusColor = colorAffordable
			}

			statusStyle := lipgloss.NewStyle().Foreground(statusColor)
			costStr := formatting.FormatCurrency(purchase.Cost)
			text = fmt.Sprintf("%s%s %s %s - %s",
				indent,
				icon,
				statusStyle.Render(statusIcon),
				node.Name,
				costStr,
			)
		}
	}

	// Apply selection highlighting
	if isSelected {
		focusedStyle := lipgloss.NewStyle().
			Foreground(colorFocused).
			Bold(true).
			Background(lipgloss.Color("238"))
		text = focusedStyle.Render(text)
	}

	return text
}

// updateScroll updates scroll offset based on selected index
func (s *PurchasesScreen) updateScroll() {
	maxLines := s.height - 4
	if maxLines < 1 {
		maxLines = 1
	}

	selectedIdx := s.tree.GetSelectedIndex()
	if selectedIdx < s.scrollOffset {
		s.scrollOffset = selectedIdx
	} else if selectedIdx >= s.scrollOffset+maxLines {
		s.scrollOffset = selectedIdx - maxLines + 1
	}
}
