package components

import (
	"fmt"
	"regexp"
	"strconv"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/yfernandes/yamlang/internal/config"
)

const (
	generalFieldUser = iota
	generalFieldCurrency
	generalFieldStartMonth
	generalFieldHorizon
	generalFieldLocale
	generalFieldCount
)

type GeneralModalModel struct {
	BaseModal
}

func NewGeneralModal(cfg *config.General, width, height int) GeneralModalModel {
	inputs := make([]textinput.Model, generalFieldCount)

	// User field
	inputs[generalFieldUser] = textinput.New()
	inputs[generalFieldUser].Placeholder = "User Name"
	inputs[generalFieldUser].CharLimit = 50
	inputs[generalFieldUser].Width = 40
	inputs[generalFieldUser].SetValue(cfg.User)

	// Currency field
	inputs[generalFieldCurrency] = textinput.New()
	inputs[generalFieldCurrency].Placeholder = "Base Currency (e.g., USD)"
	inputs[generalFieldCurrency].CharLimit = 3
	inputs[generalFieldCurrency].Width = 40
	inputs[generalFieldCurrency].SetValue(cfg.BaseCurrency)

	// Start Month field
	inputs[generalFieldStartMonth] = textinput.New()
	inputs[generalFieldStartMonth].Placeholder = "Start Month (YYYY-MM)"
	inputs[generalFieldStartMonth].CharLimit = 7
	inputs[generalFieldStartMonth].Width = 40
	inputs[generalFieldStartMonth].SetValue(cfg.StartMonth)

	// Horizon field
	inputs[generalFieldHorizon] = textinput.New()
	inputs[generalFieldHorizon].Placeholder = "Horizon Months (e.g., 12)"
	inputs[generalFieldHorizon].CharLimit = 5
	inputs[generalFieldHorizon].Width = 40
	inputs[generalFieldHorizon].SetValue(strconv.Itoa(cfg.HorizonMonths))

	// Locale field
	inputs[generalFieldLocale] = textinput.New()
	inputs[generalFieldLocale].Placeholder = "Locale (e.g., en-US)"
	inputs[generalFieldLocale].CharLimit = 10
	inputs[generalFieldLocale].Width = 40
	inputs[generalFieldLocale].SetValue(cfg.Locale)

	return GeneralModalModel{
		BaseModal: NewBaseModal(ModalEdit, inputs, generalFieldLocale+1, width, height),
	}
}

func (m GeneralModalModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m GeneralModalModel) Update(msg tea.Msg) (GeneralModalModel, tea.Cmd) {
	var cmd tea.Cmd
	m.BaseModal, cmd = m.BaseModal.Update(msg)
	return m, cmd
}

func (m GeneralModalModel) View() string {
	title := "⚙ General Settings"

	inputs := m.GetInputs()

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		RenderField("User", inputs[generalFieldUser]),
		"",
		RenderField("Base Currency", inputs[generalFieldCurrency]),
		"",
		RenderField("Start Month (YYYY-MM)", inputs[generalFieldStartMonth]),
		"",
		RenderField("Horizon Months", inputs[generalFieldHorizon]),
		"",
		RenderField("Locale (optional)", inputs[generalFieldLocale]),
	)

	return m.RenderBox(title, content)
}

func (m GeneralModalModel) Validate() error {
	inputs := m.GetInputs()

	// Validate User
	if inputs[generalFieldUser].Value() == "" {
		return fmt.Errorf("user name is required")
	}

	// Validate Currency
	currency := inputs[generalFieldCurrency].Value()
	if len(currency) != 3 {
		return fmt.Errorf("currency must be 3 characters")
	}

	// Validate Start Month
	month := inputs[generalFieldStartMonth].Value()
	if matched, _ := regexp.MatchString(`^\d{4}-\d{2}$`, month); !matched {
		return fmt.Errorf("start month must be YYYY-MM")
	}

	// Validate Horizon
	horizonStr := inputs[generalFieldHorizon].Value()
	horizon, err := strconv.Atoi(horizonStr)
	if err != nil || horizon <= 0 {
		return fmt.Errorf("horizon must be a positive integer")
	}

	return nil
}

func (m GeneralModalModel) GetValues() (config.General, error) {
	if err := m.Validate(); err != nil {
		return config.General{}, err
	}

	inputs := m.GetInputs()
	horizon, _ := strconv.Atoi(inputs[generalFieldHorizon].Value())

	return config.General{
		User:         inputs[generalFieldUser].Value(),
		BaseCurrency: inputs[generalFieldCurrency].Value(),
		StartMonth:   inputs[generalFieldStartMonth].Value(),
		HorizonMonths: horizon,
		Locale:       inputs[generalFieldLocale].Value(),
	}, nil
}
