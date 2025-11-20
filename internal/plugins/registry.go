package plugins

import (
	"context"
	"fmt"
)

// Registry manages all loaded plugins
type Registry struct {
	plugins      map[string]*Client       // plugin ID -> client
	byCapability map[string][]*Client     // capability -> clients
}

// NewRegistry creates a new plugin registry
func NewRegistry() *Registry {
	return &Registry{
		plugins:      make(map[string]*Client),
		byCapability: make(map[string][]*Client),
	}
}

// Register adds a plugin to the registry
func (r *Registry) Register(client *Client) error {
	// TODO: Implement plugin registration
	// 1. Check for ID conflicts
	// 2. Add to plugins map
	// 3. Index by capabilities
	return fmt.Errorf("not implemented")
}

// StartAll starts all registered plugins
func (r *Registry) StartAll(ctx context.Context) error {
	// TODO: Implement batch plugin startup
	// Start all plugins in parallel or sequentially
	return fmt.Errorf("not implemented")
}

// StopAll stops all plugins gracefully
func (r *Registry) StopAll(ctx context.Context) error {
	// TODO: Implement batch plugin shutdown
	return fmt.Errorf("not implemented")
}

// GetByCapability returns all plugins that support a capability
func (r *Registry) GetByCapability(capability string) []*Client {
	return r.byCapability[capability]
}

// GetByID returns a plugin by its ID
func (r *Registry) GetByID(id string) (*Client, bool) {
	client, ok := r.plugins[id]
	return client, ok
}
