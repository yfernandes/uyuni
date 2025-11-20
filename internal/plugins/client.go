package plugins

import (
	"context"
	"fmt"
	"os/exec"
)

// Client manages communication with a plugin process
type Client struct {
	config  PluginConfig
	cmd     *exec.Cmd
	// TODO: Add stdin/stdout pipes, JSON encoder/decoder
}

// PluginConfig describes how to spawn a plugin
type PluginConfig struct {
	ID           string
	Command      string
	Args         []string
	Capabilities []string
}

// NewClient creates a new plugin client
func NewClient(config PluginConfig) *Client {
	return &Client{
		config: config,
	}
}

// Start spawns the plugin process
func (c *Client) Start(ctx context.Context) error {
	// TODO: Implement plugin process spawning
	// 1. Create exec.Command
	// 2. Set up stdin/stdout pipes
	// 3. Start process
	// 4. Wait for initial handshake/ready signal (optional)
	return fmt.Errorf("not implemented")
}

// Stop terminates the plugin process gracefully
func (c *Client) Stop(ctx context.Context) error {
	// TODO: Implement graceful shutdown
	// 1. Send shutdown signal if protocol supports it
	// 2. Wait for process to exit
	// 3. Force kill if timeout
	return fmt.Errorf("not implemented")
}

// Call sends a request to the plugin and waits for response
func (c *Client) Call(ctx context.Context, capability, method string, params interface{}) (interface{}, error) {
	// TODO: Implement RPC call
	// 1. Generate unique request ID
	// 2. Create Request envelope
	// 3. Marshal to JSON
	// 4. Write to plugin stdin (with newline)
	// 5. Read response from stdout
	// 6. Unmarshal Response envelope
	// 7. Check for errors
	// 8. Return result
	return nil, fmt.Errorf("not implemented")
}

// HasCapability checks if this plugin supports a capability
func (c *Client) HasCapability(capability string) bool {
	for _, cap := range c.config.Capabilities {
		if cap == capability {
			return true
		}
	}
	return false
}
