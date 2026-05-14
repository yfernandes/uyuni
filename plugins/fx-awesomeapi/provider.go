package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

// Provider handles communication with the AwesomeAPI service
type Provider struct {
	baseURL string
	apiKey  string
	cache   *RateCache
	client  *http.Client
}

// NewProvider creates a new AwesomeAPI provider
func NewProvider(apiKey string) *Provider {
	return &Provider{
		baseURL: "https://economia.awesomeapi.com.br",
		apiKey:  apiKey,
		cache:   NewRateCache(),
		client: &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				Dial: (&net.Dialer{
					Timeout: 10 * time.Second,
				}).Dial,
				TLSHandshakeTimeout: 10 * time.Second,
			},
		},
	}
}

// GetRates fetches exchange rates from AwesomeAPI
// base: base currency (e.g., "BRL")
// symbols: target currencies (e.g., ["USD", "EUR"])
// atMonth: YYYY-MM format
func (p *Provider) GetRates(base string, symbols []string, atMonth string) (map[string]float64, error) {
	if base == "" || len(symbols) == 0 {
		return nil, fmt.Errorf("base currency and symbols are required")
	}

	result := make(map[string]float64)

	// Try to get rates from cache first
	for _, symbol := range symbols {
		if rate, ok := p.cache.Get(base, symbol, atMonth); ok {
			result[symbol] = rate
		}
	}

	// Fetch any missing rates
	missing := []string{}
	for _, symbol := range symbols {
		if _, ok := result[symbol]; !ok {
			missing = append(missing, symbol)
		}
	}

	if len(missing) == 0 {
		return result, nil // All rates cached
	}

	// Determine if we need current or historical rates
	isHistorical := isHistoricalMonth(atMonth)

	if isHistorical {
		// Historical: fetch one-by-one
		for _, symbol := range missing {
			pair := symbol + "-" + base
			rate, err := p.fetchHistoricalRate(pair, atMonth)
			if err != nil {
				return nil, fmt.Errorf("failed to fetch rate for %s: %w", pair, err)
			}
			result[symbol] = rate
			p.cache.Set(base, symbol, atMonth, rate)
		}
	} else {
		// Current/future: batch request
		pairs := []string{}
		for _, symbol := range missing {
			pairs = append(pairs, symbol+"-"+base)
		}

		rates, err := p.fetchCurrentRates(pairs)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch current rates: %w", err)
		}

		for symbol, rate := range rates {
			result[symbol] = rate
			p.cache.Set(base, symbol, atMonth, rate)
		}
	}

	return result, nil
}

// fetchCurrentRates gets rates for current/future months using /json/last endpoint
func (p *Provider) fetchCurrentRates(pairs []string) (map[string]float64, error) {
	pairStr := strings.Join(pairs, ",")
	url := p.baseURL + "/json/last/" + pairStr

	if p.apiKey != "" {
		url += "?token=" + p.apiKey
	}

	resp, err := p.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	// Response format: {"USDBRL": {"bid": "5.73", ...}, "EURBRL": {"bid": "6.10", ...}, ...}
	var rawResp map[string]map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&rawResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	result := make(map[string]float64)
	for pair, data := range rawResp {
		// Extract symbol from pair (e.g., "USDBRL" -> "USD")
		parts := strings.Split(pair, "")
		if len(parts) < 6 {
			continue
		}
		symbol := parts[0] + parts[1] + parts[2] // First 3 chars = symbol

		// Get bid price (string) and convert to float64
		if bid, ok := data["bid"].(string); ok {
			var rate float64
			fmt.Sscanf(bid, "%f", &rate)
			result[symbol] = rate
		}
	}

	return result, nil
}

// fetchHistoricalRate gets a rate for a historical month using /json/daily endpoint
func (p *Provider) fetchHistoricalRate(pair string, atMonth string) (float64, error) {
	// Parse month to get start and end dates
	// atMonth format: "2025-09"
	startDate := atMonth + "01"  // 2025-0901
	endDate := atMonth + "30"    // 2025-0930 (doesn't matter if month has fewer days)

	url := fmt.Sprintf("%s/json/daily/%s/1?start_date=%s&end_date=%s", p.baseURL, pair, startDate, endDate)

	if p.apiKey != "" {
		url += "&token=" + p.apiKey
	}

	resp, err := p.client.Get(url)
	if err != nil {
		return 0, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	// Response format: array of daily entries
	// [{"bid": "5.73", ...}, ...]
	var dailyRates []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&dailyRates); err != nil {
		return 0, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(dailyRates) == 0 {
		return 0, fmt.Errorf("no rate data found for %s in %s", pair, atMonth)
	}

	// Use first entry (most recent in range)
	if bid, ok := dailyRates[0]["bid"].(string); ok {
		var rate float64
		fmt.Sscanf(bid, "%f", &rate)
		return rate, nil
	}

	return 0, fmt.Errorf("could not extract bid price from response")
}

// isHistoricalMonth returns true if atMonth is in the past (before current month)
func isHistoricalMonth(atMonth string) bool {
	now := time.Now()
	currentYearMonth := now.Format("2006-01")

	// Simple string comparison works because YYYY-MM is sortable
	return atMonth < currentYearMonth
}
