package transactions

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
)

// LoadCSV reads transactions from a CSV file
// Expected format: id,date,from,to,amount,currency,type,config_path,installment,description
func (l *Loader) LoadCSV(path string) ([]*Transaction, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open CSV file: %w", err)
	}
	defer f.Close()

	return l.LoadCSVFromReader(f)
}

// LoadCSVFromReader reads transactions from an io.Reader
func (l *Loader) LoadCSVFromReader(r io.Reader) ([]*Transaction, error) {
	reader := csv.NewReader(r)
	
	// Read header
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV header: %w", err)
	}
	
	// Validate header (basic check)
	expectedHeader := []string{"id", "date", "from", "to", "amount", "currency", "type", "config_path", "installment", "description"}
	if len(header) < len(expectedHeader) {
		return nil, fmt.Errorf("invalid CSV header, expected at least %d columns", len(expectedHeader))
	}

	// Map header indices
	colMap := make(map[string]int)
	for i, col := range header {
		colMap[col] = i
	}

	var txs []*Transaction
	lineNum := 1 // Header is 1
	
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error reading CSV line %d: %w", lineNum, err)
		}
		lineNum++

		tx := &Transaction{}
		
		// Required fields
		tx.ID = record[colMap["id"]]
		tx.Date = record[colMap["date"]]
		tx.From = record[colMap["from"]]
		tx.To = record[colMap["to"]]
		
		amountStr := record[colMap["amount"]]
		amount, err := strconv.ParseFloat(amountStr, 64)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid amount '%s': %w", lineNum, amountStr, err)
		}
		tx.Amount = amount
		
		tx.Currency = record[colMap["currency"]]
		tx.Description = record[colMap["description"]]

		// LinkedTo fields
		linkType := record[colMap["type"]]
		configPath := record[colMap["config_path"]]
		installmentStr := record[colMap["installment"]]

		if linkType != "" || configPath != "" {
			link := &TransactionLink{
				Type: linkType,
				Path: configPath,
			}
			if installmentStr != "" {
				inst, err := strconv.Atoi(installmentStr)
				if err != nil {
					return nil, fmt.Errorf("line %d: invalid installment '%s': %w", lineNum, installmentStr, err)
				}
				link.Installment = inst
			}
			tx.LinkedTo = link
		}

		txs = append(txs, tx)
	}

	if err := l.Validate(txs); err != nil {
		return nil, err
	}

	return txs, nil
}
