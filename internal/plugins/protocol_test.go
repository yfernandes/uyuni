package plugins

import (
	"encoding/json"
	"testing"
)

func TestRequestMarshalRoundTrip(t *testing.T) {
	req := Request{
		Version:    ProtocolVersion,
		ID:         "1",
		Capability: "fx_rates",
		Method:     "GetRates",
		Params: FXRatesRequest{
			Base:    "BRL",
			Symbols: []string{"USD", "EUR"},
			AtMonth: "2025-09",
		},
	}
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var got Request
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.Version != req.Version || got.ID != req.ID || got.Capability != req.Capability || got.Method != req.Method {
		t.Errorf("fields mismatch: got %+v", got)
	}
}

func TestResponseMarshalRoundTrip(t *testing.T) {
	resp := Response{
		Version: ProtocolVersion,
		ID:      "1",
		OK:      true,
		Result: map[string]interface{}{
			"base":  "BRL",
			"rates": map[string]interface{}{"USD": 5.6},
		},
	}
	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var got Response
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !got.OK || got.ID != "1" {
		t.Errorf("unexpected: %+v", got)
	}
}

func TestResponseErrorMarshal(t *testing.T) {
	resp := Response{
		Version: ProtocolVersion,
		ID:      "2",
		OK:      false,
		Error: &ErrorInfo{
			Code:    "not_found",
			Message: "currency not found",
		},
	}
	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var got Response
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.OK || got.Error == nil || got.Error.Code != "not_found" {
		t.Errorf("unexpected: %+v", got)
	}
}
