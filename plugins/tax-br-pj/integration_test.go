package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestIntegration_Subprocess spins up the compiled binary, sends a valid request,
// and asserts numeric correctness on the response.
// Requires the binary to be built: go build -o tax-br-pj .
func TestIntegration_Subprocess(t *testing.T) {
	// Build the binary first
	build := exec.Command("go", "build", "-o", "tax-br-pj-test-bin", ".")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		t.Fatalf("build: %v", err)
	}
	defer os.Remove("tax-br-pj-test-bin")

	cmd := exec.Command("./tax-br-pj-test-bin")
	cmd.Stderr = os.Stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("stdin pipe: %v", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("stdout pipe: %v", err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer func() {
		stdin.Close()
		cmd.Wait()
	}()

	req := map[string]interface{}{
		"version":    "0.1",
		"id":         "test-001",
		"capability": "tax_calculation",
		"method":     "CalculateTax",
		"locale":     "pt-BR",
		"params": map[string]interface{}{
			"gross_amount_base": 56000.0,
			"annual_revenue":    672000.0,
			"params": map[string]interface{}{
				"pro_labore_ratio": 0.28,
				"dependents":       0.0,
				"deduction_mode":   "simplified",
			},
		},
	}
	data, _ := json.Marshal(req)
	fmt.Fprintln(stdin, string(data))

	scanner := bufio.NewScanner(stdout)
	if !scanner.Scan() {
		t.Fatal("no response from subprocess")
	}
	line := scanner.Text()

	var resp struct {
		Version string `json:"version"`
		ID      string `json:"id"`
		OK      bool   `json:"ok"`
		Result  struct {
			LineItems []struct {
				Label  string  `json:"label"`
				Amount float64 `json:"amount"`
			} `json:"line_items"`
		} `json:"result"`
		Error *struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(line), &resp); err != nil {
		t.Fatalf("unmarshal response: %v\nraw: %s", err, line)
	}
	if !resp.OK {
		t.Fatalf("response not ok: %+v", resp.Error)
	}
	if resp.ID != "test-001" {
		t.Errorf("id mismatch: %s", resp.ID)
	}
	if len(resp.Result.LineItems) != 3 {
		t.Fatalf("expected 3 line items, got %d", len(resp.Result.LineItems))
	}

	labels := []string{}
	for _, item := range resp.Result.LineItems {
		labels = append(labels, item.Label)
	}
	got := strings.Join(labels, ",")
	if got != "DAS,INSS,IRPF" {
		t.Errorf("unexpected labels: %s", got)
	}

	// DAS should be ~6090
	das := resp.Result.LineItems[0].Amount
	if das < 6000 || das > 6200 {
		t.Errorf("DAS out of expected range: %.2f", das)
	}
	// INSS should be ~897
	inss := resp.Result.LineItems[1].Amount
	if inss < 890 || inss > 910 {
		t.Errorf("INSS out of expected range: %.2f", inss)
	}
}

func TestIntegration_Subprocess_CeilingError(t *testing.T) {
	build := exec.Command("go", "build", "-o", "tax-br-pj-test-bin2", ".")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		t.Fatalf("build: %v", err)
	}
	defer os.Remove("tax-br-pj-test-bin2")

	cmd := exec.Command("./tax-br-pj-test-bin2")
	cmd.Stderr = os.Stderr
	stdin, _ := cmd.StdinPipe()
	stdout, _ := cmd.StdoutPipe()
	cmd.Start()
	defer func() { stdin.Close(); cmd.Wait() }()

	req := map[string]interface{}{
		"version":    "0.1",
		"id":         "test-002",
		"capability": "tax_calculation",
		"method":     "CalculateTax",
		"params": map[string]interface{}{
			"gross_amount_base": 500000.0,
			"annual_revenue":    6000000.0,
		},
	}
	data, _ := json.Marshal(req)
	fmt.Fprintln(stdin, string(data))

	scanner := bufio.NewScanner(stdout)
	scanner.Scan()
	var resp struct {
		OK    bool            `json:"ok"`
		Error json.RawMessage `json:"error"`
	}
	json.Unmarshal(scanner.Bytes(), &resp)
	if resp.OK {
		t.Error("expected ok=false for revenue above ceiling")
	}
}
