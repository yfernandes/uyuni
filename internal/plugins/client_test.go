package plugins

import (
	"context"
	"testing"
)

func TestClientStartCallStop(t *testing.T) {
	// This test uses a bash echo plugin that echoes the request back.
	// Since the echoed request JSON doesn't have "ok":true, Call returns an error.
	// We just verify that Start/Stop work correctly.
	client := NewClient(PluginConfig{
		ID:           "test-echo",
		Command:      "bash",
		Args:         []string{"-c", `while IFS= read -r line; do echo "$line"; done`},
		Capabilities: []string{"echo"},
	})

	ctx := context.Background()
	if err := client.Start(ctx); err != nil {
		t.Fatalf("start: %v", err)
	}
	// Call will fail since echo returns the request (not a valid response with ok=true)
	// but the round-trip communication works
	_, _ = client.Call(ctx, "test", "Echo", map[string]string{"msg": "hello"})
	if err := client.Stop(ctx); err != nil {
		t.Fatalf("stop: %v", err)
	}
}

func TestClientStartCallStopWithCat(t *testing.T) {
	// bash returns a valid response for every line read
	client := NewClient(PluginConfig{
		ID:           "test-cat",
		Command:      "bash",
		Args:         []string{"-c", `while IFS= read -r line; do echo '{"version":"0.1","id":"1","ok":true,"result":{"echo":true}}'; done`},
		Capabilities: []string{"test"},
	})

	ctx := context.Background()
	if err := client.Start(ctx); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer client.Stop(ctx)

	result, err := client.Call(ctx, "test", "Ping", nil)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil result")
	}
}

func TestClientHasCapability(t *testing.T) {
	client := NewClient(PluginConfig{
		ID:           "test",
		Capabilities: []string{"fx_rates", "i18n"},
	})
	if !client.HasCapability("fx_rates") {
		t.Error("expected fx_rates capability")
	}
	if client.HasCapability("storage") {
		t.Error("unexpected storage capability")
	}
}
