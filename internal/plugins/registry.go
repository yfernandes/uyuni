package plugins

import (
	"context"
	"fmt"
	"strings"
)

// Registry manages all loaded plugins
type Registry struct {
	plugins      map[string]*Client
	byCapability map[string][]*Client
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
	if _, exists := r.plugins[client.config.ID]; exists {
		return fmt.Errorf("plugin %q already registered", client.config.ID)
	}
	r.plugins[client.config.ID] = client
	for _, cap := range client.config.Capabilities {
		r.byCapability[cap] = append(r.byCapability[cap], client)
	}
	return nil
}

// StartAll starts all registered plugins
func (r *Registry) StartAll(ctx context.Context) error {
	var started []*Client
	for _, client := range r.plugins {
		if err := client.Start(ctx); err != nil {
			for _, s := range started {
				s.Stop(ctx)
			}
			return fmt.Errorf("start plugin %s: %w", client.config.ID, err)
		}
		started = append(started, client)
	}
	return nil
}

// StopAll stops all plugins gracefully
func (r *Registry) StopAll(ctx context.Context) error {
	var errs []string
	for _, client := range r.plugins {
		if err := client.Stop(ctx); err != nil {
			errs = append(errs, err.Error())
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("errors stopping plugins: %s", strings.Join(errs, "; "))
	}
	return nil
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
