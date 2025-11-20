package i18n

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// MessageID represents a translatable message identifier
type MessageID string

// Common message IDs
const (
	MsgBalanceSummary    MessageID = "balance.summary"
	MsgPurchasePlan      MessageID = "purchase.plan"
	MsgMonthlyProjection MessageID = "monthly.projection"
	MsgTotalIncome       MessageID = "total.income"
	MsgTotalExpenses     MessageID = "total.expenses"
	// TODO: Add more message IDs as needed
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
	// TODO: Implement catalog loading
	// 1. Build file path: catalogsDir/locale.yaml (e.g. locales/pt-BR.yaml)
	// 2. Read YAML file
	// 3. Unmarshal into Catalog (map[MessageID]string)
	// 4. Return catalog

	return nil, fmt.Errorf("not implemented")
}

// LoadAll loads all available catalogs
func (l *CatalogLoader) LoadAll() (map[string]Catalog, error) {
	// TODO: Implement loading all catalogs
	// 1. List all .yaml files in catalogsDir
	// 2. For each file, extract locale from filename
	// 3. Load catalog
	// 4. Return map[locale]Catalog

	return nil, fmt.Errorf("not implemented")
}

// placeholder to avoid unused import error during scaffolding
var _ = os.ErrNotExist
var _ = yaml.Marshal
