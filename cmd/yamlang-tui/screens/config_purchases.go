package screens

import (
	"fmt"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/components"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/formatting"
	"github.com/yfernandes/yamlang/internal/config"
)

// purchaseTreeItem represents a single purchase node in the flattened list for navigation
type purchaseTreeItem struct {
	fullID         string
	node           *config.PurchaseNode
	depth          int
	isLastChild    bool // whether this is the last child of its parent
	ancestorIsLast []bool // whether each ancestor is the last child (for tree connectors)
}

type ConfigPurchasesScreen struct {
	config        *config.Config
	items         []purchaseTreeItem // flat list for navigation
	filteredItems []purchaseTreeItem // items matching search
	cursor        int
	scrollOffset  int // first visible item index
	expandedNodes map[string]bool    // track which nodes are expanded
	width         int
	height        int

	// Search
	searchBar   components.SearchBar
	isSearching bool
}

func NewConfigPurchasesScreen(cfg *config.Config, width, height int) *ConfigPurchasesScreen {
	items := buildPurchaseTreeItems(cfg.Purchases.Items, "", nil)

	// Start with all nodes expanded
	expandedNodes := make(map[string]bool)
	for _, item := range items {
		if len(item.node.Children) > 0 {
			expandedNodes[item.fullID] = true
		}
	}

	return &ConfigPurchasesScreen{
		config:        cfg,
		items:         items,
		filteredItems: nil,
		cursor:        0,
		expandedNodes: expandedNodes,
		width:         width,
		height:        height,
		searchBar:     components.NewSearchBar(),
	}
}

// buildPurchaseTreeItems creates a flat list from the purchase tree for cursor navigation
func buildPurchaseTreeItems(nodes map[string]config.PurchaseNode, prefix string, ancestorIsLast []bool) []purchaseTreeItem {
	var items []purchaseTreeItem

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

		item := purchaseTreeItem{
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
			items = append(items, buildPurchaseTreeItems(node.Children, fullID, newAncestorIsLast)...)
		}
	}

	return items
}

// calculatePurchaseSubtotal recursively sums the cost of all descendants
func calculatePurchaseSubtotal(node *config.PurchaseNode) float64 {
	if node == nil {
		return 0
	}
	subtotal := node.Cost
	for _, child := range node.Children {
		subtotal += calculatePurchaseSubtotal(&child)
	}
	return subtotal
}

func formatPurchaseLabel(id string, node *config.PurchaseNode) string {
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
			costStr += formatting.GetSymbol(node.Currency)
		}
		costStr += "]"
		sb.WriteString(costStr)
	}

	// Show subtotal for parent nodes
	if len(node.Children) > 0 {
		subtotal := calculatePurchaseSubtotal(node)
		subtotalStr := fmt.Sprintf(" (⊕ %.2f ", subtotal)
		if node.Currency != "" {
			subtotalStr += formatting.GetSymbol(node.Currency)
		}
		subtotalStr += ")"

		subtotalStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#f9e2af"))
		sb.WriteString(subtotalStyle.Render(subtotalStr))
	}

	if node.Priority != nil {
		sb.WriteString(fmt.Sprintf(" (P:%d/%s)", node.Priority.Level, node.Priority.Mode))
	} else if node.P != nil {
		sb.WriteString(fmt.Sprintf(" (P:%d)", *node.P))
	}

	if node.Account != "" {
		sb.WriteString(fmt.Sprintf(" (@%s)", node.Account))
	}

	return sb.String()
}

func (s *ConfigPurchasesScreen) Init() tea.Cmd {
	return nil
}

func (s *ConfigPurchasesScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Handle Search Mode
	if s.isSearching {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			if msg.String() == "esc" {
				s.isSearching = false
				s.searchBar.SetActive(false)
				s.filteredItems = nil
				return s, nil
			}
			if msg.String() == "enter" {
				s.isSearching = false
				s.searchBar.SetActive(false)
				return s, nil
			}
		}
		
		var sbCmd tea.Cmd
		s.searchBar, sbCmd = s.searchBar.Update(msg)
		
		// Perform search if value changed
		s.performSearch()
		
		return s, sbCmd
	}

	// Handle Normal Mode
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "/":
			s.isSearching = true
			s.searchBar.SetActive(true)
			return s, s.searchBar.Init()
			
		case "esc":
			if s.filteredItems != nil {
				s.filteredItems = nil
				return s, nil
			}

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
			currentList := s.items
			if s.filteredItems != nil {
				currentList = s.filteredItems
			}
			
			if s.cursor >= 0 && s.cursor < len(currentList) {
				item := currentList[s.cursor]
				if len(item.node.Children) > 0 {
					s.expandedNodes[item.fullID] = !s.expandedNodes[item.fullID]
				}
			}
		}
	}
	return s, nil
}

func (s *ConfigPurchasesScreen) performSearch() {
	query := strings.ToLower(s.searchBar.Value())
	if query == "" {
		s.filteredItems = nil
		return
	}

	var matches []purchaseTreeItem
	matchedIDs := make(map[string]bool)

	// 1. Find matches
	for _, item := range s.items {
		if strings.Contains(strings.ToLower(item.fullID), query) || 
		   strings.Contains(strings.ToLower(item.node.Label), query) {
			matchedIDs[item.fullID] = true
			
			// Add ancestors
			parts := strings.Split(item.fullID, ".")
			for i := 1; i < len(parts); i++ {
				parentID := strings.Join(parts[:i], ".")
				matchedIDs[parentID] = true
			}
		}
	}

	// 2. Filter items preserving order
	for _, item := range s.items {
		if matchedIDs[item.fullID] {
			matches = append(matches, item)
			// Auto-expand matched parents so matches are visible
			if len(item.node.Children) > 0 {
				s.expandedNodes[item.fullID] = true
			}
		}
	}
	
	s.filteredItems = matches
	s.cursor = 0 // Reset cursor
}

// getVisibleItems returns indices of all visible items (respecting expand/collapse state)
func (s *ConfigPurchasesScreen) getVisibleItems() []int {
	targetList := s.items
	if s.filteredItems != nil {
		targetList = s.filteredItems
	}

	var visible []int
	for i := range targetList {
		if s.isItemVisible(i) {
			visible = append(visible, i)
		}
	}
	return visible
}

// isItemVisible checks if an item should be displayed based on parent expansion state
func (s *ConfigPurchasesScreen) isItemVisible(idx int) bool {
	targetList := s.items
	if s.filteredItems != nil {
		targetList = s.filteredItems
	}
	
	item := targetList[idx]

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

// getParentID returns the parent ID of a node (e.g., "tech.laptop" -> "tech")
func (s *ConfigPurchasesScreen) getParentID(fullID string) string {
	parts := strings.Split(fullID, ".")
	if len(parts) <= 1 {
		return ""
	}
	return strings.Join(parts[:len(parts)-1], ".")
}

// updateScroll adjusts scrollOffset to keep cursor in optimal position
func (s *ConfigPurchasesScreen) updateScroll() {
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
	// Height - overhead = height - 6 (or 9 if searching)
	overhead := 6
	if s.isSearching || s.filteredItems != nil {
		overhead += 3
	}
	availableHeight := s.height - overhead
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

func (s *ConfigPurchasesScreen) View() string {
	baseStyle := lipgloss.NewStyle().
		Padding(1, 2)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#89b4fa")).
		MarginBottom(1)

	hintsStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6c7086")).
		MarginTop(1)

	title := titleStyle.Render("🛍 Purchases")
	hints := hintsStyle.Render("a: add | e: edit | d: delete | j/k: navigate | /: search | Esc: back")

	treeContent := s.renderPurchaseTree()
	
	// Add search bar if active or if we have a filter
	var searchView string
	if s.isSearching || s.filteredItems != nil {
		searchView = s.searchBar.View()
	}

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		treeContent,
		"",
		searchView,
		hints,
	)

	return baseStyle.Render(content)
}

func (s *ConfigPurchasesScreen) renderPurchaseTree() string {
	targetList := s.items
	if s.filteredItems != nil {
		targetList = s.filteredItems
	}

	if len(targetList) == 0 {
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6c7086")).
			Render("No purchases found")
	}

	// Calculate available height for tree items
	overhead := 6
	if s.isSearching || s.filteredItems != nil {
		overhead += 3
	}
	availableHeight := s.height - overhead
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
	lines = append(lines, "Purchases")

	// Render visible items within scroll window
	endIdx := visibleStartIdx + availableHeight
	if endIdx > len(visibleIndices) {
		endIdx = len(visibleIndices)
	}

	for i := visibleStartIdx; i < endIdx; i++ {
		itemIdx := visibleIndices[i]
		item := targetList[itemIdx]
		isSelected := itemIdx == s.cursor
		line := s.renderPurchaseItem(item, isSelected)
		lines = append(lines, line)
	}

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

func (s *ConfigPurchasesScreen) renderPurchaseItem(item purchaseTreeItem, selected bool) string {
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

	// Extract just the last ID part (e.g., "laptop" from "tech.laptop")
	parts := strings.Split(item.fullID, ".")
	id := parts[len(parts)-1]
	label := formatPurchaseLabel(id, item.node)

	return prefix + itemStyle.Render(label)
}

func (s *ConfigPurchasesScreen) buildTreePrefix(item purchaseTreeItem) string {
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

func (s *ConfigPurchasesScreen) SetSize(width, height int) {
	s.width = width
	s.height = height
}

func (s *ConfigPurchasesScreen) GetSelectedID() string {
	currentList := s.items
	if s.filteredItems != nil {
		currentList = s.filteredItems
	}
	if s.cursor < 0 || s.cursor >= len(currentList) {
		return ""
	}
	return currentList[s.cursor].fullID
}

func (s *ConfigPurchasesScreen) UpdateData(cfg *config.Config) {
	s.config = cfg
	s.items = buildPurchaseTreeItems(cfg.Purchases.Items, "", nil)
	s.filteredItems = nil
	s.searchBar.SetActive(false)
	s.isSearching = false
	
	if s.cursor >= len(s.items) {
		s.cursor = len(s.items) - 1
	}
	if s.cursor < 0 {
		s.cursor = 0
	}
}
