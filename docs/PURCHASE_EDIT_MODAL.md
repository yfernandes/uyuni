# Purchase Edit Modal Feature

## Overview
Added modal dialogs for creating and editing purchase properties in the TUI config purchases screen.

## Usage
1. Navigate to the Purchases screen (Tab key)
2. Select a purchase using j/k navigation
3. Press `e` to open the edit modal
4. Use Tab/↓ and Shift+Tab/↑ to navigate between fields
5. Edit the following properties:
   - **Label**: Purchase name/description
   - **Cost**: Purchase cost (float value)
   - **Priority**: Purchase priority (integer)
6. Press Enter to save and re-simulate
7. Press Esc to cancel without saving

## Implementation Details

### New Files
- `cmd/uyuni-tui/components/modal.go` - Purchase modal component with:
  - Multi-field text input support (label, cost, priority)
  - Field navigation (Tab/Shift+Tab, ↑/↓)
  - Validation for all fields
  - Centered modal rendering with border

- `cmd/uyuni-tui/components/modal_test.go` - Comprehensive tests for:
  - Modal initialization
  - Field validation (empty, invalid, negative values)
  - Value extraction

### Modified Files
- `cmd/uyuni-tui/model.go` - Added modal state:
  - `purchaseModalOpen bool` - Modal visibility flag
  - `purchaseModal PurchaseModalModel` - Modal component instance

- `cmd/uyuni-tui/messages.go` - Added purchase edit message type:
  - `PurchaseEditedMsg` - Message for purchase edits (future use)

- `cmd/uyuni-tui/update.go` - Modal event handling:
  - Check for modal state before other handlers (priority)
  - Open modal on `e` key in purchases screen
  - `updatePurchaseModal()` - Handles modal interactions
  - Window size updates propagate to modal

- `cmd/uyuni-tui/view.go` - Modal rendering:
  - `renderPurchaseModal()` - Renders modal overlay with dimmed background
  - Updated footer hints to show "e: edit" option

- `cmd/uyuni-tui/screens/config_purchases.go` - Purchase selection:
  - `GetSelectedPurchase()` - Returns currently selected purchase

## Validation Rules
- **Label**: Cannot be empty
- **Cost**: Must be a positive number (> 0)
- **Priority**: Must be a non-negative integer (≥ 0)

## Known Limitations
1. **Limited Fields**: The legacy purchase modal edits label, cost, and priority. The config purchase modal supports persisted config edits, but not every advanced purchase field has first-class editing UX.

2. **No Undo**: Once saved, changes update the YAML file and trigger re-simulation. There is no undo functionality.

## Future Enhancements
- Add more editable fields (payment method, installments, etc.)
- Add confirmation dialog for destructive changes
- Implement undo/redo functionality

## Testing
All component tests pass:
```bash
go test ./cmd/uyuni-tui/components -v
```

Tests cover:
- Modal initialization with purchase data
- Field validation (7 test cases)
- Value extraction and type conversion
