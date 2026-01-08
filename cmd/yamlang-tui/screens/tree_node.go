package screens

import (
	"fmt"
	"strings"

	"github.com/yfernandes/yamlang/pkg/yamlang"
)

// TreeNode represents a node in the purchase tree
type TreeNode struct {
	Name       string        // Display name
	IsFolder   bool          // True if this is a category folder
	Purchase   *yamlang.ScheduledPurchase // Nil if folder, set if leaf
	Children   []*TreeNode
	Expanded   bool
	Level      int // Depth in tree
	ID         string // Unique identifier (path-based)
}

// TreeView manages the purchase tree and navigation
type TreeView struct {
	root           *TreeNode
	allNodes       []*TreeNode      // Flat list of all nodes for navigation
	selectedIndex  int              // Index in flattened visible nodes
	visibleNodes   []*TreeNode      // Currently visible nodes (after filtering by expansion)
	expandedPaths  map[string]bool  // Track which paths are expanded
}

// NewTreeView creates a tree from flattened purchases
func NewTreeView(purchases []*yamlang.ScheduledPurchase) *TreeView {
	tv := &TreeView{
		expandedPaths: make(map[string]bool),
		selectedIndex: 0,
	}

	// Build tree from purchases
	root := &TreeNode{
		Name:     "purchases",
		IsFolder: true,
		Children: []*TreeNode{},
		Level:    0,
		ID:       "purchases",
		Expanded: true,
	}

	// Group purchases by category path (not used for now but kept for reference)
	purchasesByPath := make(map[string]*yamlang.ScheduledPurchase)
	for _, p := range purchases {
		// Build path key for lookup
		purchasesByPath[p.ID] = p
	}

	// Build tree structure
	nodesByPath := make(map[string]*TreeNode)
	nodesByPath["purchases"] = root

	for _, purchase := range purchases {
		tv.addPurchaseToTree(root, purchase, nodesByPath)
	}

	tv.root = root
	tv.expandAll() // Start with all expanded
	tv.selectedIndex = 0

	return tv
}

// addPurchaseToTree adds a purchase to the tree structure
func (tv *TreeView) addPurchaseToTree(root *TreeNode, purchase *yamlang.ScheduledPurchase, nodesByPath map[string]*TreeNode) {
	// Parse the purchase ID which is in dot notation
	// e.g., "purchases.gadgets.laptop" or "gadgets.laptop"
	parts := strings.Split(purchase.ID, ".")

	// Remove "purchases" prefix if present
	if len(parts) > 0 && parts[0] == "purchases" {
		parts = parts[1:]
	}

	// If no parts after removing prefix, skip
	if len(parts) == 0 {
		return
	}

	// Navigate/create the tree structure
	currentNode := root
	pathBuilt := []string{"purchases"}

	// Create intermediate folder nodes
	for i := 0; i < len(parts)-1; i++ {
		part := parts[i]
		pathBuilt = append(pathBuilt, part)
		pathKey := strings.Join(pathBuilt, "/")

		var node *TreeNode
		if existing, ok := nodesByPath[pathKey]; ok {
			node = existing
		} else {
			node = &TreeNode{
				Name:     part,
				IsFolder: true,
				Children: []*TreeNode{},
				Level:    i + 1,
				ID:       pathKey,
				Expanded: true,
			}
			nodesByPath[pathKey] = node
			currentNode.Children = append(currentNode.Children, node)
		}
		currentNode = node
	}

	// Create leaf node for the purchase
	leafName := parts[len(parts)-1]
	leafNode := &TreeNode{
		Name:     leafName,
		IsFolder: false,
		Purchase: purchase,
		Level:    len(parts),
		ID:       purchase.ID,
		Expanded: false,
	}
	currentNode.Children = append(currentNode.Children, leafNode)
}

// expandAll expands all nodes
func (tv *TreeView) expandAll() {
	tv.walkTree(tv.root, func(node *TreeNode) {
		node.Expanded = true
		tv.expandedPaths[node.ID] = true
	})
	tv.rebuildVisibleNodes()
}

// collapseAll collapses all non-root nodes
func (tv *TreeView) collapseAll() {
	tv.walkTree(tv.root, func(node *TreeNode) {
		if node != tv.root && node.IsFolder {
			node.Expanded = false
			delete(tv.expandedPaths, node.ID)
		}
	})
	tv.rebuildVisibleNodes()
}

// toggleExpanded toggles expansion of the selected node
func (tv *TreeView) toggleExpanded() {
	if tv.selectedIndex >= 0 && tv.selectedIndex < len(tv.visibleNodes) {
		node := tv.visibleNodes[tv.selectedIndex]
		if node.IsFolder {
			node.Expanded = !node.Expanded
			if node.Expanded {
				tv.expandedPaths[node.ID] = true
			} else {
				delete(tv.expandedPaths, node.ID)
			}
			tv.rebuildVisibleNodes()
		}
	}
}

// rebuildVisibleNodes rebuilds the visible node list based on expansion state
func (tv *TreeView) rebuildVisibleNodes() {
	tv.visibleNodes = []*TreeNode{}
	// Walk children of root, not root itself
	if tv.root.IsFolder && tv.root.Expanded {
		for _, child := range tv.root.Children {
			tv.walkVisibleTree(child, func(node *TreeNode) {
				tv.visibleNodes = append(tv.visibleNodes, node)
			})
		}
	}
}

// walkVisibleTree walks the tree and only includes visible nodes
func (tv *TreeView) walkVisibleTree(node *TreeNode, fn func(*TreeNode)) {
	fn(node)
	if node.IsFolder && node.Expanded {
		for _, child := range node.Children {
			tv.walkVisibleTree(child, fn)
		}
	}
}

// walkTree walks the entire tree regardless of expansion
func (tv *TreeView) walkTree(node *TreeNode, fn func(*TreeNode)) {
	fn(node)
	for _, child := range node.Children {
		tv.walkTree(child, fn)
	}
}

// Navigate moves up/down in the visible nodes
func (tv *TreeView) NavigateUp() {
	if tv.selectedIndex > 0 {
		tv.selectedIndex--
	}
}

func (tv *TreeView) NavigateDown() {
	if tv.selectedIndex < len(tv.visibleNodes)-1 {
		tv.selectedIndex++
	}
}

// ExpandCurrent expands the current node
func (tv *TreeView) ExpandCurrent() {
	if tv.selectedIndex >= 0 && tv.selectedIndex < len(tv.visibleNodes) {
		node := tv.visibleNodes[tv.selectedIndex]
		if node.IsFolder && !node.Expanded {
			node.Expanded = true
			tv.expandedPaths[node.ID] = true
			tv.rebuildVisibleNodes()
		}
	}
}

// CollapseCurrent collapses the current node
func (tv *TreeView) CollapseCurrent() {
	if tv.selectedIndex >= 0 && tv.selectedIndex < len(tv.visibleNodes) {
		node := tv.visibleNodes[tv.selectedIndex]
		if node.IsFolder && node.Expanded {
			node.Expanded = false
			delete(tv.expandedPaths, node.ID)
			tv.rebuildVisibleNodes()
		}
	}
}

// GetSelectedPurchase returns the currently selected purchase if it's a leaf node
func (tv *TreeView) GetSelectedPurchase() *yamlang.ScheduledPurchase {
	if tv.selectedIndex >= 0 && tv.selectedIndex < len(tv.visibleNodes) {
		node := tv.visibleNodes[tv.selectedIndex]
		if !node.IsFolder {
			return node.Purchase
		}
	}
	return nil
}

// GetSelectedNode returns the currently selected node
func (tv *TreeView) GetSelectedNode() *TreeNode {
	if tv.selectedIndex >= 0 && tv.selectedIndex < len(tv.visibleNodes) {
		return tv.visibleNodes[tv.selectedIndex]
	}
	return nil
}

// SetSize is a no-op for tree view
func (tv *TreeView) SetSize(width, height int) {
	// Tree view doesn't need size management
}

// RenderNode renders a single tree node with proper formatting
func (tv *TreeView) RenderNode(node *TreeNode, isSelected bool) string {
	// Build indentation
	indent := strings.Repeat("  ", node.Level)

	// Build icon
	icon := "  "
	if node.IsFolder {
		if node.Expanded {
			icon = "▼ "
		} else {
			icon = "▶ "
		}
	} else {
		icon = "• "
	}

	// Build display text
	text := fmt.Sprintf("%s%s%s", indent, icon, node.Name)

	// Add purchase info for leaf nodes
	if !node.IsFolder && node.Purchase != nil {
		statusIcon := "✗"
		if node.Purchase.ScheduledAt != nil {
			statusIcon = "✓"
		}
		text = fmt.Sprintf("%s (%s) - %.2f", text, statusIcon, node.Purchase.Cost)
	}

	return text
}

// GetVisibleNodes returns all currently visible nodes
func (tv *TreeView) GetVisibleNodes() []*TreeNode {
	return tv.visibleNodes
}

// GetSelectedIndex returns the currently selected index
func (tv *TreeView) GetSelectedIndex() int {
	return tv.selectedIndex
}

// SetSelectedIndex sets the selected index
func (tv *TreeView) SetSelectedIndex(idx int) {
	if idx >= 0 && idx < len(tv.visibleNodes) {
		tv.selectedIndex = idx
	}
}
