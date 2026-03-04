package i18n

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// MessageID represents a translatable message identifier
type MessageID string

// Common message IDs
const (
	MsgBalanceSummary      MessageID = "balance.summary"
	MsgPurchasePlan        MessageID = "purchase.plan"
	MsgMonthlyProjection   MessageID = "monthly.projection"
	MsgTotalIncome         MessageID = "total.income"
	MsgTotalExpenses       MessageID = "total.expenses"
	MsgNetCashflow         MessageID = "net.cashflow"
	MsgMonthLabel          MessageID = "month.label"
	MsgAccountLabel        MessageID = "account.label"
	MsgDebtLabel           MessageID = "debt.label"
	MsgPurchaseScheduled   MessageID = "purchase.scheduled"
	MsgPurchaseUnaffordable MessageID = "purchase.unaffordable"
	MsgVarianceOver        MessageID = "variance.over"
	MsgVarianceUnder       MessageID = "variance.under"
)

// Catalog is a collection of translated messages for a locale
type Catalog map[MessageID]string

// CatalogLoader loads message catalogs from YAML files
type CatalogLoader struct {
	catalogsDir string
}

// NewCatalogLoader creates a new catalog loader
func NewCatalogLoader(catalogsDir string) *CatalogLoader {
	return &CatalogLoader{
		catalogsDir: catalogsDir,
	}
}

// Load loads a catalog for a specific locale
func (l *CatalogLoader) Load(locale string) (Catalog, error) {
	filePath := filepath.Join(l.catalogsDir, locale+".yaml")
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("reading catalog file %s: %w", filePath, err)
	}

	var catalog Catalog
	if err := yaml.Unmarshal(data, &catalog); err != nil {
		return nil, fmt.Errorf("unmarshaling catalog file %s: %w", filePath, err)
	}

	return catalog, nil
}

// LoadAll loads all available catalogs
func (l *CatalogLoader) LoadAll() (map[string]Catalog, error) {
	files, err := os.ReadDir(l.catalogsDir)
	if err != nil {
		return nil, fmt.Errorf("reading catalogs directory %s: %w", l.catalogsDir, err)
	}

	catalogs := make(map[string]Catalog)
	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".yaml") {
			continue
		}

		locale := strings.TrimSuffix(file.Name(), ".yaml")
		catalog, err := l.Load(locale)
		if err != nil {
			return nil, fmt.Errorf("loading catalog for locale %s: %w", locale, err)
		}
		catalogs[locale] = catalog
	}

	return catalogs, nil
}
