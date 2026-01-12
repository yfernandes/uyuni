package main

import (
	"strings"

	"github.com/yfernandes/yamlang/internal/config"
)

// Helpers for Purchase Tree Traversal

func getPurchaseFromConfig(items map[string]config.PurchaseNode, id string) *config.PurchaseNode {
	parts := strings.Split(id, ".")
	current := items
	for i := 0; i < len(parts)-1; i++ {
		if node, ok := current[parts[i]]; ok {
			current = node.Children
		} else {
			return nil
		}
	}
	if node, ok := current[parts[len(parts)-1]]; ok {
		return &node
	}
	return nil
}

func setPurchaseInConfig(items map[string]config.PurchaseNode, id string, purchase config.PurchaseNode) {
	parts := strings.Split(id, ".")
	current := items
	for i := 0; i < len(parts)-1; i++ {
		part := parts[i]
		node, exists := current[part]
		if !exists {
			node = config.PurchaseNode{Children: make(map[string]config.PurchaseNode)}
		}
		if node.Children == nil {
			node.Children = make(map[string]config.PurchaseNode)
		}
		current[part] = node
		current = node.Children
	}
	
	finalKey := parts[len(parts)-1]
	if existing, exists := current[finalKey]; exists {
		purchase.Children = existing.Children
	}
	current[finalKey] = purchase
}

func deletePurchaseFromConfig(items map[string]config.PurchaseNode, id string) {
	parts := strings.Split(id, ".")
	current := items
	for i := 0; i < len(parts)-1; i++ {
		if node, ok := current[parts[i]]; ok {
			current = node.Children
		} else {
			return
		}
	}
	delete(current, parts[len(parts)-1])
}

func updatePurchaseInConfig(items map[string]config.PurchaseNode, id string, label string, cost float64, priority int) bool {
	// Strip "purchases." prefix if present (since we're already in Purchases.Items)
	// Also strip "purchases.purchases." if it's duplicated
	id = strings.TrimPrefix(id, "purchases.purchases.")
	id = strings.TrimPrefix(id, "purchases.")

	// Split the ID into path components
	parts := strings.Split(id, ".")
	if len(parts) == 0 {
		return false
	}

	// Navigate to the target node
	currentItems := items
	for i := 0; i < len(parts)-1; i++ {
		node, exists := currentItems[parts[i]]
		if !exists {
			return false
		}
		if len(node.Children) == 0 {
			return false // Path leads to a leaf node, can't continue
		}
		currentItems = node.Children
	}

	// Update the final node
	finalKey := parts[len(parts)-1]
	if node, exists := currentItems[finalKey]; exists {
		node.Label = label
		node.Cost = cost
		if node.Priority == nil {
			node.Priority = &config.Priority{}
		}
		node.Priority.Level = priority
		node.Priority.Mode = "absolute" // Keep as absolute for simplicity
		currentItems[finalKey] = node
		return true
	}

	return false
}

// Helpers for Expense Tree Traversal

func getExpenseFromConfig(expenses map[string]config.ExpenseNode, id string) *config.ExpenseNode {
	parts := strings.Split(id, ".")
	current := expenses
	for i := 0; i < len(parts)-1; i++ {
		if node, ok := current[parts[i]]; ok {
			current = node.Children
		} else {
			return nil
		}
	}
	if node, ok := current[parts[len(parts)-1]]; ok {
		return &node
	}
	return nil
}

func setExpenseInConfig(expenses map[string]config.ExpenseNode, id string, expense config.ExpenseNode) {
	parts := strings.Split(id, ".")
	current := expenses
	for i := 0; i < len(parts)-1; i++ {
		part := parts[i]
		node, exists := current[part]
		if !exists {
			node = config.ExpenseNode{Children: make(map[string]config.ExpenseNode)}
		}
		if node.Children == nil {
			node.Children = make(map[string]config.ExpenseNode)
		}
		current[part] = node // Update the node in current map (crucial if it was a value copy)
		current = node.Children
	}
	
	// Set the final node
	finalKey := parts[len(parts)-1]
	// Preserve children if updating existing node
	if existing, exists := current[finalKey]; exists {
		expense.Children = existing.Children
	}
	current[finalKey] = expense
}

func deleteExpenseFromConfig(expenses map[string]config.ExpenseNode, id string) {
	parts := strings.Split(id, ".")
	current := expenses
	for i := 0; i < len(parts)-1; i++ {
		if node, ok := current[parts[i]]; ok {
			current = node.Children
		} else {
			return // Path not found
		}
	}
	delete(current, parts[len(parts)-1])
}
