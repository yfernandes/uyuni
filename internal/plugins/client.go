package plugins

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

// Client manages communication with a plugin process
type Client struct {
	config PluginConfig
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout *bufio.Scanner
	mu     sync.Mutex
	nextID uint64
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

// ID returns the plugin's configured ID.
func (c *Client) ID() string { return c.config.ID }

// Start spawns the plugin process
func (c *Client) Start(ctx context.Context) error {
	c.cmd = exec.CommandContext(ctx, c.config.Command, c.config.Args...)
	var err error
	c.stdin, err = c.cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("stdin pipe: %w", err)
	}
	stdoutPipe, err := c.cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("stdout pipe: %w", err)
	}
	c.stdout = bufio.NewScanner(stdoutPipe)
	if err := c.cmd.Start(); err != nil {
		return fmt.Errorf("start plugin %s: %w", c.config.ID, err)
	}
	return nil
}

// Stop terminates the plugin process gracefully
func (c *Client) Stop(_ context.Context) error {
	if c.stdin != nil {
		c.stdin.Close()
	}
	if c.cmd == nil || c.cmd.Process == nil {
		return nil
	}
	done := make(chan error, 1)
	go func() { done <- c.cmd.Wait() }()
	select {
	case <-done:
		return nil
	case <-time.After(5 * time.Second):
		c.cmd.Process.Kill()
		return fmt.Errorf("plugin %s killed after timeout", c.config.ID)
	}
}

// Call sends a request to the plugin and waits for response
func (c *Client) Call(_ context.Context, capability, method string, params interface{}) (interface{}, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	id := strconv.FormatUint(atomic.AddUint64(&c.nextID, 1), 10)
	req := Request{
		Version:    ProtocolVersion,
		ID:         id,
		Capability: capability,
		Method:     method,
		Params:     params,
	}
	data, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}
	data = append(data, '\n')
	if _, err := c.stdin.Write(data); err != nil {
		return nil, fmt.Errorf("write to plugin: %w", err)
	}

	if !c.stdout.Scan() {
		if err := c.stdout.Err(); err != nil {
			return nil, fmt.Errorf("read from plugin: %w", err)
		}
		return nil, fmt.Errorf("plugin closed stdout")
	}

	var resp Response
	if err := json.Unmarshal(c.stdout.Bytes(), &resp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	if !resp.OK {
		if resp.Error != nil {
			return nil, fmt.Errorf("plugin error [%s]: %s", resp.Error.Code, resp.Error.Message)
		}
		return nil, fmt.Errorf("plugin returned ok=false with no error details")
	}
	return resp.Result, nil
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
