package i18n

import (
	"strings"
	"testing"
)

func TestTranslatorT(t *testing.T) {
	cat := Catalog{
		MsgBalanceSummary: "Balance Summary",
	}
	tr := NewTranslator("en-US", cat, nil)

	if tr.T(MsgBalanceSummary) != "Balance Summary" {
		t.Errorf("expected 'Balance Summary', got '%s'", tr.T(MsgBalanceSummary))
	}
}

func TestTranslatorTWithArgs(t *testing.T) {
	cat := Catalog{
		MsgBalanceSummary: "Summary for %s",
	}
	tr := NewTranslator("en-US", cat, nil)

	if tr.T(MsgBalanceSummary, "2025-01") != "Summary for 2025-01" {
		t.Errorf("expected 'Summary for 2025-01', got '%s'", tr.T(MsgBalanceSummary, "2025-01"))
	}
}

func TestTranslatorFallback(t *testing.T) {
	cat := Catalog{}
	fallback := Catalog{
		MsgBalanceSummary: "English Summary",
	}
	tr := NewTranslator("pt-BR", cat, fallback)

	if tr.T(MsgBalanceSummary) != "English Summary" {
		t.Errorf("expected 'English Summary', got '%s'", tr.T(MsgBalanceSummary))
	}

	if tr.T("unknown.id") != "unknown.id" {
		t.Errorf("expected 'unknown.id', got '%s'", tr.T("unknown.id"))
	}
}

func TestFormatCurrency(t *testing.T) {
	trUS := NewTranslator("en-US", nil, nil)
	trBR := NewTranslator("pt-BR", nil, nil)

	// US Currency: "$1,234.56"
	resUS := trUS.FormatCurrency(1234.56, "USD")
	// The exact format can vary depending on the environment/version of x/text
	// but it should contain "$" and "1,234.56"
	if !strings.Contains(resUS, "$") || !strings.Contains(resUS, "1,234.56") {
		t.Errorf("en-US currency formatting incorrect: got '%s'", resUS)
	}

	// BR Currency: "R$ 1.234,56"
	resBR := trBR.FormatCurrency(1234.56, "BRL")
	// Note: in some versions it might be "R$1.234,56" without space
	if !strings.Contains(resBR, "R$") || !strings.Contains(resBR, "1.234,56") {
		t.Errorf("pt-BR currency formatting incorrect: got '%s'", resBR)
	}
}

func TestFormatMonth(t *testing.T) {
	trUS := NewTranslator("en-US", nil, nil)
	trBR := NewTranslator("pt-BR", nil, nil)

	resUS := trUS.FormatMonth("2025-01")
	if resUS != "Jan 2025" {
		t.Errorf("en-US month formatting incorrect: expected 'Jan 2025', got '%s'", resUS)
	}

	resBR := trBR.FormatMonth("01/2025")
	if resBR != "Jan 2025" {
		t.Errorf("pt-BR month formatting incorrect: expected 'Jan 2025', got '%s'", resBR)
	}
}

func TestFormatNumber(t *testing.T) {
	trUS := NewTranslator("en-US", nil, nil)
	trBR := NewTranslator("pt-BR", nil, nil)

	resUS := trUS.FormatNumber(1234.56)
	if resUS != "1,234.56" {
		t.Errorf("en-US number formatting incorrect: expected '1,234.56', got '%s'", resUS)
	}

	resBR := trBR.FormatNumber(1234.56)
	if resBR != "1.234,56" {
		t.Errorf("pt-BR number formatting incorrect: expected '1.234,56', got '%s'", resBR)
	}
}
