package screens

import (
	"fmt"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/yfernandes/yamlang/internal/config"
)

// expenseTreeItem represents a single expense node in the flattened list for navigation
type expenseTreeItem struct {
	fullID         string
	node           *config.ExpenseNode
	depth          int
	isLastChild    bool // whether this is the last child of its parent
	ancestorIsLast []bool // whether each ancestor is the last child (for tree connectors)
}

type ExpensesScreen struct {
	config        *config.Config
	items         []expenseTreeItem // flat list for navigation
	cursor        int
	scrollOffset  int // first visible item index
	expandedNodes map[string]bool   // track which nodes are expanded
	width         int
	height        int
}

func NewExpensesScreen(cfg *config.Config, width, height int) *ExpensesScreen {
	items := buildExpenseTreeItems(cfg.Expenses, "", nil)

	// Start with all nodes expanded
	expandedNodes := make(map[string]bool)
	for _, item := range items {
		if len(item.node.Children) > 0 {
			expandedNodes[item.fullID] = true
		}
	}

	return &ExpensesScreen{
		config:        cfg,
		items:         items,
		cursor:        0,
		expandedNodes: expandedNodes,
		width:         width,
		height:        height,
	}
}

// buildExpenseTreeItems creates a flat list from the expense tree for cursor navigation
func buildExpenseTreeItems(nodes map[string]config.ExpenseNode, prefix string, ancestorIsLast []bool) []expenseTreeItem {
	var items []expenseTreeItem

	keys := make([]string, 0, len(nodes))
	for k := range nodes {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for idx, id := range keys {
		node := nodes[id]
		fullID := id
		if prefix != "" {
			fullID = prefix + "." + id
		}

		depth := strings.Count(fullID, ".") + 1
		isLast := idx == len(keys)-1

		item := expenseTreeItem{
			fullID:      fullID,
			node:        &node,
			depth:       depth,
			isLastChild: isLast,
		}
		// Store ancestor chain for rendering
		item.ancestorIsLast = append([]bool{}, ancestorIsLast...)

		items = append(items, item)

		if len(node.Children) > 0 {
			newAncestorIsLast := append(ancestorIsLast, isLast)
			items = append(items, buildExpenseTreeItems(node.Children, fullID, newAncestorIsLast)...)
		}
	}

	return items
}

// calculateExpenseSubtotal recursively sums the cost of all descendants
func calculateExpenseSubtotal(node *config.ExpenseNode) float64 {
	if node == nil {
		return 0
	}
	subtotal := node.Cost
	for _, child := range node.Children {
		subtotal += calculateExpenseSubtotal(&child)
	}
	return subtotal
}

func formatExpenseLabel(id string, node *config.ExpenseNode) string {
	var sb strings.Builder
	sb.WriteString(id)

	if node.Label != "" {
		sb.WriteString(": ")
		sb.WriteString(node.Label)
	}

	// Show item cost if it has one
	if node.Cost > 0 {
		costStr := fmt.Sprintf(" [%.2f ", node.Cost)
		if node.Currency != "" {
			costStr += getCurrencySymbol(node.Currency)
		}
		costStr += "]"
		sb.WriteString(costStr)
	}

	// Show subtotal for parent nodes
	if len(node.Children) > 0 {
		subtotal := calculateExpenseSubtotal(node)
		subtotalStr := fmt.Sprintf(" (⊕ %.2f ", subtotal)
		if node.Currency != "" {
			subtotalStr += getCurrencySymbol(node.Currency)
		}
		subtotalStr += ")"

		subtotalStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#94e2d5"))
		sb.WriteString(subtotalStyle.Render(subtotalStr))
	}

	if node.Account != "" {
		sb.WriteString(fmt.Sprintf(" (@%s)", node.Account))
	}

	return sb.String()
}

func (s *ExpensesScreen) Init() tea.Cmd {
	return nil
}

func (s *ExpensesScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "j", "down":
			visibleItems := s.getVisibleItems()
			for i := range visibleItems {
				if visibleItems[i] == s.cursor && i < len(visibleItems)-1 {
					s.cursor = visibleItems[i+1]
					s.updateScroll()
					break
				}
			}
		case "k", "up":
			visibleItems := s.getVisibleItems()
			for i := range visibleItems {
				if visibleItems[i] == s.cursor && i > 0 {
					s.cursor = visibleItems[i-1]
					s.updateScroll()
					break
				}
			}
		case " ":
			// Toggle expand/collapse of current node
			if s.cursor >= 0 && s.cursor < len(s.items) {
				item := s.items[s.cursor]
				if len(item.node.Children) > 0 {
					s.expandedNodes[item.fullID] = !s.expandedNodes[item.fullID]
				}
			}
		}
	}
	return s, nil
}

// getVisibleItems returns indices of all visible items (respecting expand/collapse state)
func (s *ExpensesScreen) getVisibleItems() []int {
	var visible []int
	for i := range s.items {
		if s.isItemVisible(i) {
			visible = append(visible, i)
		}
	}
	return visible
}

// isItemVisible checks if an item should be displayed based on parent expansion state
func (s *ExpensesScreen) isItemVisible(idx int) bool {
	item := s.items[idx]

	// Root-level items (depth 1) are always visible
	if item.depth == 1 {
		return true
	}

	// For nested items, check if all ancestors are expanded
	parentID := s.getParentID(item.fullID)
	for parentID != "" {
		if !s.expandedNodes[parentID] {
			return false
		}
		parentID = s.getParentID(parentID)
	}

	return true
}

// getParentID returns the parent ID of a node (e.g., "housing.rent" -> "housing")
func (s *ExpensesScreen) getParentID(fullID string) string {
	parts := strings.Split(fullID, ".")
	if len(parts) <= 1 {
		return ""
	}
	return strings.Join(parts[:len(parts)-1], ".")
}

// updateScroll adjusts scrollOffset to keep cursor in optimal position
func (s *ExpensesScreen) updateScroll() {
	visibleItems := s.getVisibleItems()
	if len(visibleItems) == 0 {
		return
	}

	// Find cursor position in visible items list
	var cursorVisibleIdx int
	found := false
	for i, itemIdx := range visibleItems {
		if itemIdx == s.cursor {
			cursorVisibleIdx = i
			found = true
			break
		}
	}
	if !found {
		return // Cursor is not visible (shouldn't happen in normal flow)
	}

	// Calculate available height for tree items
	// Height - padding (2) - title (1) - empty line (1) - hints (1) - root line (1) = height - 6
	availableHeight := s.height - 6
	if availableHeight < 1 {
		return // Not enough space, don't scroll
	}

	// Position of cursor relative to scroll offset (both in terms of visible items)
	cursorOnScreen := cursorVisibleIdx - s.scrollOffset

	// Calculate thirds
	topThird := availableHeight / 3
	bottomThird := (availableHeight * 2) / 3

	// Scroll up if cursor is in upper third
	if cursorOnScreen < topThird && s.scrollOffset > 0 {
		s.scrollOffset = cursorVisibleIdx - topThird
		if s.scrollOffset < 0 {
			s.scrollOffset = 0
		}
	}

	// Scroll down if cursor is in lower third
	if cursorOnScreen > bottomThird {
		s.scrollOffset = cursorVisibleIdx - bottomThird
		maxScroll := len(visibleItems) - availableHeight
		if s.scrollOffset > maxScroll {
			s.scrollOffset = maxScroll
		}
		if s.scrollOffset < 0 {
			s.scrollOffset = 0
		}
	}
}

func (s *ExpensesScreen) View() string {
	baseStyle := lipgloss.NewStyle().
		Padding(1, 2)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#f38ba8")).
		MarginBottom(1)

	hintsStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6c7086")).
		MarginTop(1)

	title := titleStyle.Render("💸 Expenses")
	hints := hintsStyle.Render("a: add | e: edit | d: delete | j/k: navigate | Esc: back")

	treeContent := s.renderExpenseTree()

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		treeContent,
		"",
		hints,
	)

	return baseStyle.Render(content)
}

func (s *ExpensesScreen) renderExpenseTree() string {
	if len(s.items) == 0 {
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6c7086")).
			Render("No expenses configured")
	}

	// Calculate available height for tree items
	availableHeight := s.height - 6
	if availableHeight < 1 {
		availableHeight = 1
	}

	// Get visible items and calculate what to render
	visibleIndices := s.getVisibleItems()

	// Start rendering from scrollOffset
	visibleStartIdx := s.scrollOffset
	if visibleStartIdx > len(visibleIndices) {
		visibleStartIdx = len(visibleIndices)
	}

	// Render root + visible items as a tree
	var lines []string
	lines = append(lines, "Expenses")

	// Render visible items within scroll window
	endIdx := visibleStartIdx + availableHeight
	if endIdx > len(visibleIndices) {
		endIdx = len(visibleIndices)
	}

	for i := visibleStartIdx; i < endIdx; i++ {
		itemIdx := visibleIndices[i]
		item := s.items[itemIdx]
		isSelected := itemIdx == s.cursor
		line := s.renderExpenseItem(item, isSelected)
		lines = append(lines, line)
	}

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

func (s *ExpensesScreen) renderExpenseItem(item expenseTreeItem, selected bool) string {
	// Build prefix based on depth and whether this is last child
	prefix := s.buildTreePrefix(item)

	itemStyle := lipgloss.NewStyle()

	if selected {
		itemStyle = itemStyle.
			Foreground(lipgloss.Color("#cdd6f4")).
			Background(lipgloss.Color("#45475a")).
			Bold(true).
			Padding(0, 1)
	} else {
		itemStyle = itemStyle.
			Foreground(lipgloss.Color("#cdd6f4"))
	}

	// Extract just the last ID part (e.g., "rent" from "housing.rent")
	parts := strings.Split(item.fullID, ".")
	id := parts[len(parts)-1]
	label := formatExpenseLabel(id, item.node)

	return prefix + itemStyle.Render(label)
}

func (s *ExpensesScreen) buildTreePrefix(item expenseTreeItem) string {
	hasChildren := len(item.node.Children) > 0
	isExpanded := s.expandedNodes[item.fullID]

	// Expansion indicator
	var expIndicator string
	if hasChildren {
		if isExpanded {
			expIndicator = "▼"
		} else {
			expIndicator = "▶"
		}
	} else {
		expIndicator = " "
	}

	// For depth 1 items (direct children of root), show ├─ or └─
	if item.depth == 1 {
		if item.isLastChild {
			return "└─ " + expIndicator + " "
		}
		return "├─ " + expIndicator + " "
	}

	// For nested items, build the prefix with proper indentation and connectors
	var prefix strings.Builder

	// Add vertical connectors for ancestor levels
	for i := 0; i < len(item.ancestorIsLast); i++ {
		if item.ancestorIsLast[i] {
			// Ancestor was last child, use spaces
			prefix.WriteString("   ")
		} else {
			// Ancestor was not last child, use vertical line
			prefix.WriteString("│  ")
		}
	}

	// Add connector for this item
	if item.isLastChild {
		prefix.WriteString("└─ ")
	} else {
		prefix.WriteString("├─ ")
	}

	prefix.WriteString(expIndicator)
	prefix.WriteString(" ")

	return prefix.String()
}

func (s *ExpensesScreen) SetSize(width, height int) {
	s.width = width
	s.height = height
}

func (s *ExpensesScreen) GetSelectedID() string {
	if s.cursor < 0 || s.cursor >= len(s.items) {
		return ""
	}
	return s.items[s.cursor].fullID
}

func (s *ExpensesScreen) UpdateData(cfg *config.Config) {
	s.config = cfg
	s.items = buildExpenseTreeItems(cfg.Expenses, "", nil)

	// Reinitialize expandedNodes with newly loaded data
	s.expandedNodes = make(map[string]bool)
	for _, item := range s.items {
		if len(item.node.Children) > 0 {
			s.expandedNodes[item.fullID] = true
		}
	}

	if s.cursor >= len(s.items) {
		s.cursor = len(s.items) - 1
	}
	if s.cursor < 0 {
		s.cursor = 0
	}
}
